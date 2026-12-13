#!/bin/sh

iname="./fastulong2real.wat"
oname="./fastulong2real.wasm"

wat2wasm \
	"${iname}" \
	-o "${oname}" \
	--enable-relaxed-simd \
	--enable-tail-call || exec sh -c '
		echo unable to compile.
		exit 1
'
