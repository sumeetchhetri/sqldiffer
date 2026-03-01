
# Oracle support is built in by default; GOTAGS=nooracle leaves it out (no cgo/Oracle client needed)
GOTAGS ?=

# regenerate protos/differ.pb.go after editing protos/differ.proto (needs protoc + protoc-gen-go)
deps:
	protoc -Iprotos --go_out=protos --go_opt=paths=source_relative protos/differ.proto

schema_gen: clean
	go build -tags "$(GOTAGS)" -gcflags="-l=4" -ldflags="-s -w" -o bin/schema_gen ./schema_gen

diff_gen: clean
	go build -tags "$(GOTAGS)" -gcflags="-l=4" -ldflags="-s -w" -o bin/diff_gen ./diff_gen

win_version:
	env GOOS=windows GOARCH=amd64 CGO_ENABLED=1 CXX=$(CROSS_CXX) CC=$(CROSS_CC) CGO_CFLAGS="-I$(ORCL_INSCL_PATH)/sdk/include" CGO_LDFLAGS="-L$(ORCL_INSCL_PATH) -L$(ORCL_INSCL_PATH)/sdk/msvc -lstdc++ -loci" go build -v -tags "noPkgConfig $(GOTAGS)" -gcflags="-l=4" -ldflags="-s -w" -o bin/schema_gen.exe ./schema_gen
	env GOOS=windows GOARCH=amd64 CGO_ENABLED=1 CXX=$(CROSS_CXX) CC=$(CROSS_CC) CGO_CFLAGS="-I$(ORCL_INSCL_PATH)/sdk/include" CGO_LDFLAGS="-L$(ORCL_INSCL_PATH) -L$(ORCL_INSCL_PATH)/sdk/msvc -lstdc++ -loci" go build -v -tags "noPkgConfig $(GOTAGS)" -gcflags="-l=4" -ldflags="-s -w" -o bin/diff_gen.exe ./diff_gen

all: schema_gen diff_gen

all_wo_orcl:
	$(MAKE) GOTAGS=nooracle all

all_wo_orcl_wver:
	$(MAKE) GOTAGS=nooracle win_version

clean:
	rm -rf bin
	mkdir bin