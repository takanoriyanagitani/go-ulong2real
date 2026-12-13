#!/bin/bash

bin="./cmd/ulong2real/ulong2real"

converter="./fastulong2real.wasm"

wasmSizeLimit=1048576

export ENV_WASM_SIZE_LIMIT=$wasmSizeLimit
export ENV_WASM_PATH="${converter}"

input0(){
	dd \
		if=/dev/zero \
		bs=65536 \
		count=1 \
		status=none
}

input1(){
	seq 1 8192 |
		while read line; do
			printf '0100 0000 0000 0000\n'
		done |
			xxd -r -ps
}

echo zeros
input0 | "${bin}" | od -t f4
echo

echo ones
input1 | "${bin}" | od -t f4
echo

echo bench
dd if=/dev/zero bs=1048576 count=16384 status=none |
	"${bin}" |
	dd of=/dev/null bs=1048576 status=progress
