(module

	;; Page 0: unused
	;; Page 1: Input bytes: 8192 uint64
	;; Page 2: Output bytes: 8192 float32
	(memory (export "memory") 3)

	(func $offset4read (export "offset4read") (result i32)
		i32.const 0x0001_0000
	)

	(func $offset4write (export "offset4write") (result i32)
		i32.const 0x0002_0000
	)

	(func $convert (export "convert")
		(local $rptr i32)
		(local $wptr i32)
		(local $i i32)

		i32.const 65536 local.set $i
		i32.const 0x0001_0000 local.set $rptr
		i32.const 0x0002_0000 local.set $wptr

		loop
		  local.get $wptr local.get $rptr i64.load offset=0 f32.convert_i64_u
			f32.store offset=0

		  local.get $wptr local.get $rptr i64.load offset=8 f32.convert_i64_u
			f32.store offset=4

		  local.get $wptr local.get $rptr i64.load offset=16 f32.convert_i64_u
			f32.store offset=8

		  local.get $wptr local.get $rptr i64.load offset=24 f32.convert_i64_u
			f32.store offset=12

		  local.get $wptr local.get $rptr i64.load offset=32 f32.convert_i64_u
			f32.store offset=16

		  local.get $wptr local.get $rptr i64.load offset=40 f32.convert_i64_u
			f32.store offset=20

		  local.get $wptr local.get $rptr i64.load offset=48 f32.convert_i64_u
			f32.store offset=24

		  local.get $wptr local.get $rptr i64.load offset=56 f32.convert_i64_u
			f32.store offset=28

		  local.get $rptr i32.const 64 i32.add local.set $rptr
		  local.get $wptr i32.const 32 i32.add local.set $wptr
			local.get $i i32.const 64 i32.sub local.tee $i br_if 0
		end
	)

)
