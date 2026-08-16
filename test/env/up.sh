#!/usr/bin/env bash
# Start a throwaway database in docker for test/e2e.sh and print the env to export.
# Usage: eval "$(test/env/up.sh <postgres|mariadb|mysql|oracle|sqlserver>)"
#        test/env/up.sh down <engine>
set -euo pipefail
wait_for() { for _ in $(seq 1 120); do if eval "$1" >/dev/null 2>&1; then return 0; fi; sleep 2; done; echo "timed out: $1" >&2; return 1; }

if [ "${1:-}" = down ]; then docker rm -f "sqld-${2:?engine}" >/dev/null; exit 0; fi
engine=${1:?usage: $0 <postgres|mariadb|mysql|oracle|sqlserver>}
name=sqld-$engine
docker rm -f "$name" >/dev/null 2>&1 || true

case $engine in
postgres)
  docker run -d --name "$name" -p 15432:5432 -e POSTGRES_PASSWORD=postgres postgres:16 >/dev/null
  wait_for "docker exec $name pg_isready -U postgres"
  echo "export PGHOST=localhost PGPORT=15432 PGUSER=postgres PGPASSWORD=postgres"
  ;;
mariadb | mysql)
  img=mariadb:10.11; [ "$engine" = mysql ] && img=mysql:8.4
  docker run -d --name "$name" -p 13306:3306 -e MYSQL_ROOT_PASSWORD=root -e MARIADB_ROOT_PASSWORD=root "$img" >/dev/null
  # over TCP: the image's first-run init uses a socket-only temporary server, then restarts
  wait_for "docker exec $name sh -c 'mysql -h127.0.0.1 -uroot -proot -e \"select 1\" 2>/dev/null || mariadb -h127.0.0.1 -uroot -proot -e \"select 1\"'"
  echo "export MYHOST=127.0.0.1 MYPORT=13306 MYUSER=root MYPASSWORD=root"
  ;;
oracle)
  docker run -d --name "$name" -p 11521:1521 -e ORACLE_PASSWORD=orapass gvenzl/oracle-free:23-slim >/dev/null
  wait_for "docker logs $name 2>&1 | grep -q 'DATABASE IS READY TO USE'"
  # godror needs an Oracle client at runtime; reuse the one inside the image unless ORACLE_HOME is set
  if [ -z "${ORACLE_HOME:-}" ]; then
    oh=${XDG_CACHE_HOME:-$HOME/.cache}/sqldiffer/oracle_home
    if [ ! -d "$oh" ]; then
      mkdir -p "$(dirname "$oh")"
      docker cp "$name:$(docker exec "$name" bash -c 'echo $ORACLE_HOME')" "$oh"
      for l in /usr/lib/x86_64-linux-gnu/libaio.so.1t64 /usr/lib64/libaio.so.1; do [ -e "$l" ] && ln -sf "$l" "$oh/lib/libaio.so.1" && break; done
    fi
    echo "export ORACLE_HOME=$oh LD_LIBRARY_PATH=$oh/lib"
  fi
  echo "export ORAHOST=localhost ORAPORT=11521 ORASERVICE=FREEPDB1 ORASYSPW=orapass ORASQLPLUSADDR=localhost:1521 SQLPLUS='docker exec -i $name sqlplus -s'"
  ;;
sqlserver)
  docker run -d --name "$name" -p 11433:1433 -e ACCEPT_EULA=Y -e MSSQL_SA_PASSWORD='Sqld1ffer!' mcr.microsoft.com/mssql/server:2022-latest >/dev/null
  wait_for "docker exec $name /opt/mssql-tools18/bin/sqlcmd -C -S localhost -U sa -P 'Sqld1ffer!' -Q 'select 1'"
  echo "export MSHOST=localhost MSPORT=11433 MSUSER=sa MSPASSWORD='Sqld1ffer!' SQLCMD_SERVER=localhost,1433 SQLCMD='docker exec -i $name /opt/mssql-tools18/bin/sqlcmd -C -b'"
  ;;
*) echo "unknown engine $engine" >&2; exit 2 ;;
esac
