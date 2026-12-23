sensor:
	clang -O2 -g -target bpf -I/usr/include/x86_64-linux-gnu -c bpf/lab.c -o lab.o
test:
	go test -race -cover ./...
