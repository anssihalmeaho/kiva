
ns silo

new-kv = proc()
	import kiva
	import stddbc
	import stdser

	args = argslist()
	path = head(args)
	options = if( gt(len(args) 1)
		head(rest(args))
		map()
	)
	open-ok open-err db = call(kiva.open-kv-store path options):
	call(stddbc.assert open-ok open-err)

	val-to-bytes = proc(input-value)
		ok err data = call(stdser.encode input-value):
		call(stddbc.assert ok err)
		data
	end

	close = proc()
		call(kiva.close db)
	end

	putkv = proc(key val)
		bkey = call(val-to-bytes key)
		bval = if( eq(type(val) 'opaque:bytearray')
			val
			call(val-to-bytes val)
		)
		call(kiva.put db bkey bval)
	end

	getv = proc(key)
		bkey = call(val-to-bytes key)
		ok err bval = call(kiva.get db bkey):
		if(eq(err 'key not found') return(list(false '')))
		if(not(ok) error(err))
		dec-ok dec-err val = call(stdser.decode bval):
		call(stddbc.assert dec-ok dec-err)
		list(true val)
	end

	getb = proc(key)
		bkey = call(val-to-bytes key)
		ok err bval = call(kiva.get db bkey):
		cond(
			ok
			list(true bval)

			eq(err 'key not found') list(false '')
			list(false '')

			error(err)
		)
	end

	delv = proc(key)
		bkey = call(val-to-bytes key)
		call(kiva.delete db bkey)
	end

	iter = proc()
		call(new-iter db)
	end

	map(
		'putkv' putkv
		'getv'  getv
		'close' close
		'getb'  getb
		'delv'  delv
		'iter'  iter
	)
end

new-iter = proc(db)
	import kiva
	import stddbc
	import stdser

	it = call(kiva.iterator db)

	next = proc()
		call(kiva.iter-next it)
	end

	key = proc()
		keyb = call(kiva.iter-key it)
		dec-ok dec-err keyv = call(stdser.decode keyb):
		call(stddbc.assert dec-ok dec-err)
		keyv
	end

	value = proc()
		valb = call(kiva.iter-value it)
		dec-ok dec-err val = call(stdser.decode valb):
		call(stddbc.assert dec-ok dec-err)
		val
	end

	it-err = proc()
		call(kiva.iter-error it)
	end

	map(
		'next'   next
		'key'    key
		'value'  value
		'it-err' it-err
	)
end

endns
