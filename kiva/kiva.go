package kiva

import (
	"embed"

	"github.com/anssihalmeaho/funl/funl"
	"github.com/anssihalmeaho/funl/std"

	"github.com/anssihalmeaho/kivi/kivi"
)

type KVProc func(frame *funl.Frame, arguments []funl.Value) (retVal funl.Value)

type OpaqueKivaIter struct {
	it *kivi.Iterator
}

func (opa *OpaqueKivaIter) TypeName() string {
	return "kiva-iter"
}

func (opa *OpaqueKivaIter) Str() string {
	return "kiva-iter"
}

func (opa *OpaqueKivaIter) Equals(with funl.OpaqueAPI) bool {
	_, ok := with.(*OpaqueKivaIter)
	return ok
}

type OpaqueKivaDB struct {
	db *kivi.KVStore
}

func (opa *OpaqueKivaDB) TypeName() string {
	return "kiva-db"
}

func (opa *OpaqueKivaDB) Str() string {
	return "kiva-db"
}

func (opa *OpaqueKivaDB) Equals(with funl.OpaqueAPI) bool {
	_, ok := with.(*OpaqueKivaDB)
	return ok
}

//go:embed silo/*.fnl
var silo embed.FS

func SiloCode() []byte {
	data, err := silo.ReadFile("silo/silo.fnl")
	if err != nil {
		panic(err)
	}
	return data
}

func GetKVIterator(name string) KVProc {
	return func(frame *funl.Frame, arguments []funl.Value) (retVal funl.Value) {
		l := len(arguments)
		if l != 1 {
			funl.RunTimeError2(frame, "%s: wrong amount of arguments (%d)", name, l)
		}
		if arguments[0].Kind != funl.OpaqueValue {
			funl.RunTimeError2(frame, "%s: requires opaque value for 1st arg.", name)
		}
		store := arguments[0].Data.(*OpaqueKivaDB)
		return funl.Value{Kind: funl.OpaqueValue, Data: &OpaqueKivaIter{it: store.db.Iterator()}}
	}
}

func GetKVIterKey(name string) KVProc {
	return func(frame *funl.Frame, arguments []funl.Value) (retVal funl.Value) {
		l := len(arguments)
		if l != 1 {
			funl.RunTimeError2(frame, "%s: wrong amount of arguments (%d)", name, l)
		}
		if arguments[0].Kind != funl.OpaqueValue {
			funl.RunTimeError2(frame, "%s: requires opaque value for 1st arg.", name)
		}
		iter := arguments[0].Data.(*OpaqueKivaIter)
		return funl.Value{
			Kind: funl.OpaqueValue,
			Data: std.NewOpaqueByteArray(iter.it.Key()),
		}
	}
}

func GetKVIterValue(name string) KVProc {
	return func(frame *funl.Frame, arguments []funl.Value) (retVal funl.Value) {
		l := len(arguments)
		if l != 1 {
			funl.RunTimeError2(frame, "%s: wrong amount of arguments (%d)", name, l)
		}
		if arguments[0].Kind != funl.OpaqueValue {
			funl.RunTimeError2(frame, "%s: requires opaque value for 1st arg.", name)
		}
		iter := arguments[0].Data.(*OpaqueKivaIter)
		return funl.Value{
			Kind: funl.OpaqueValue,
			Data: std.NewOpaqueByteArray(iter.it.Value()),
		}
	}
}

func GetKVIterError(name string) KVProc {
	return func(frame *funl.Frame, arguments []funl.Value) (retVal funl.Value) {
		l := len(arguments)
		if l != 1 {
			funl.RunTimeError2(frame, "%s: wrong amount of arguments (%d)", name, l)
		}
		if arguments[0].Kind != funl.OpaqueValue {
			funl.RunTimeError2(frame, "%s: requires opaque value for 1st arg.", name)
		}
		iter := arguments[0].Data.(*OpaqueKivaIter)

		err := iter.it.Error()
		var errText string
		if err != nil {
			errText = err.Error()
		}
		values := []funl.Value{
			{
				Kind: funl.BoolValue,
				Data: err != nil,
			},
			{
				Kind: funl.StringValue,
				Data: errText,
			},
		}
		return funl.MakeListOfValues(frame, values)
	}
}

func GetKVIterNext(name string) KVProc {
	return func(frame *funl.Frame, arguments []funl.Value) (retVal funl.Value) {
		l := len(arguments)
		if l != 1 {
			funl.RunTimeError2(frame, "%s: wrong amount of arguments (%d)", name, l)
		}
		if arguments[0].Kind != funl.OpaqueValue {
			funl.RunTimeError2(frame, "%s: requires opaque value for 1st arg.", name)
		}
		iter := arguments[0].Data.(*OpaqueKivaIter)
		return funl.Value{Kind: funl.BoolValue, Data: iter.it.Next()}
	}
}

func GetKVClose(name string) KVProc {
	return func(frame *funl.Frame, arguments []funl.Value) (retVal funl.Value) {
		l := len(arguments)
		if l != 1 {
			funl.RunTimeError2(frame, "%s: wrong amount of arguments (%d)", name, l)
		}
		if arguments[0].Kind != funl.OpaqueValue {
			funl.RunTimeError2(frame, "%s: requires opaque value for 1st arg.", name)
		}

		store := arguments[0].Data.(*OpaqueKivaDB)
		err := store.db.Close()
		var errText string
		if err != nil {
			errText = err.Error()
		}
		values := []funl.Value{
			{
				Kind: funl.BoolValue,
				Data: err == nil,
			},
			{
				Kind: funl.StringValue,
				Data: errText,
			},
		}
		return funl.MakeListOfValues(frame, values)
	}
}

func GetKVGet(name string) KVProc {
	return func(frame *funl.Frame, arguments []funl.Value) (retVal funl.Value) {
		l := len(arguments)
		if l != 2 {
			funl.RunTimeError2(frame, "%s: wrong amount of arguments (%d)", name, l)
		}
		if arguments[0].Kind != funl.OpaqueValue {
			funl.RunTimeError2(frame, "%s: requires opaque value for 1st arg.", name)
		}
		if arguments[1].Kind != funl.OpaqueValue {
			funl.RunTimeError2(frame, "%s: requires opaque value for 2nd arg.", name)
		}

		store := arguments[0].Data.(*OpaqueKivaDB)
		key := arguments[1].Data.(*std.OpaqueByteArray)
		valBytes, err := store.db.Get(key.GetBytes())
		var errText string
		if err != nil {
			errText = err.Error()
		}
		values := []funl.Value{
			{
				Kind: funl.BoolValue,
				Data: err == nil,
			},
			{
				Kind: funl.StringValue,
				Data: errText,
			},
			{
				Kind: funl.OpaqueValue,
				Data: std.NewOpaqueByteArray(valBytes),
			},
		}
		return funl.MakeListOfValues(frame, values)
	}
}

func GetKVDelete(name string) KVProc {
	return func(frame *funl.Frame, arguments []funl.Value) (retVal funl.Value) {
		l := len(arguments)
		if l != 2 {
			funl.RunTimeError2(frame, "%s: wrong amount of arguments (%d)", name, l)
		}
		if arguments[0].Kind != funl.OpaqueValue {
			funl.RunTimeError2(frame, "%s: requires opaque value for 1st arg.", name)
		}
		if arguments[1].Kind != funl.OpaqueValue {
			funl.RunTimeError2(frame, "%s: requires opaque value for 2nd arg.", name)
		}

		store := arguments[0].Data.(*OpaqueKivaDB)
		key := arguments[1].Data.(*std.OpaqueByteArray)
		err := store.db.Delete(key.GetBytes())
		var errText string
		if err != nil {
			errText = err.Error()
		}
		values := []funl.Value{
			{
				Kind: funl.BoolValue,
				Data: err == nil,
			},
			{
				Kind: funl.StringValue,
				Data: errText,
			},
		}
		return funl.MakeListOfValues(frame, values)
	}
}

func GetKVPut(name string) KVProc {
	return func(frame *funl.Frame, arguments []funl.Value) (retVal funl.Value) {
		l := len(arguments)
		if l != 3 {
			funl.RunTimeError2(frame, "%s: wrong amount of arguments (%d)", name, l)
		}
		if arguments[0].Kind != funl.OpaqueValue {
			funl.RunTimeError2(frame, "%s: requires opaque value for 1st arg.", name)
		}
		if arguments[1].Kind != funl.OpaqueValue {
			funl.RunTimeError2(frame, "%s: requires opaque value for 2nd arg.", name)
		}
		if arguments[2].Kind != funl.OpaqueValue {
			funl.RunTimeError2(frame, "%s: requires opaque value for 3rd arg.", name)
		}

		store := arguments[0].Data.(*OpaqueKivaDB)
		key := arguments[1].Data.(*std.OpaqueByteArray)
		val := arguments[2].Data.(*std.OpaqueByteArray)
		err := store.db.Put(key.GetBytes(), val.GetBytes())
		var errText string
		if err != nil {
			errText = err.Error()
		}
		values := []funl.Value{
			{
				Kind: funl.BoolValue,
				Data: err == nil,
			},
			{
				Kind: funl.StringValue,
				Data: errText,
			},
		}
		return funl.MakeListOfValues(frame, values)
	}
}

func GetOpenKVStore(name string) KVProc {
	return func(frame *funl.Frame, arguments []funl.Value) (retVal funl.Value) {
		l := len(arguments)
		if l != 1 && l != 2 {
			funl.RunTimeError2(frame, "%s: wrong amount of arguments (%d)", name, l)
		}
		if arguments[0].Kind != funl.StringValue {
			funl.RunTimeError2(frame, "%s: requires string value for 1st arg.", name)
		}

		options := kivi.Options{}
		if l > 1 {
			if arguments[1].Kind != funl.MapValue {
				funl.RunTimeError2(frame, "%s: requires map value for 2nd arg.", name)
			}
			keyvals := funl.HandleKeyvalsOP(frame, []*funl.Item{{Type: funl.ValueItem, Data: arguments[1]}})
			kvListIter := funl.NewListIterator(keyvals)
			for {
				nextKV := kvListIter.Next()
				if nextKV == nil {
					break
				}
				kvIter := funl.NewListIterator(*nextKV)
				keyv := *(kvIter.Next())
				valv := *(kvIter.Next())
				if keyv.Kind != funl.StringValue {
					funl.RunTimeError2(frame, "%s: info key not a string: %v", name, keyv)
				}
				switch keyStr := keyv.Data.(string); keyStr {
				case "wasted-ratio":
					if valv.Kind != funl.IntValue {
						funl.RunTimeError2(frame, "%s: %s value not int value: %v", name, keyStr, keyv)
					}
					wastedRatio, convOK := valv.Data.(int)
					if !convOK {
						funl.RunTimeError2(frame, "%s: %s value not int: %v", name, keyStr, keyv)
					}
					options.WastedRatioPercent = wastedRatio

				case "min-wasted-bytes":
					if valv.Kind != funl.IntValue {
						funl.RunTimeError2(frame, "%s: %s value not int value: %v", name, keyStr, keyv)
					}
					minWastedBytes, convOK := valv.Data.(int)
					if !convOK {
						funl.RunTimeError2(frame, "%s: %s value not int: %v", name, keyStr, keyv)
					}
					options.MinWastedBytes = minWastedBytes
				}
			}
		}

		path := arguments[0].Data.(string)

		db, err := kivi.OpenKVStore(path, options)

		if err != nil {
			values := []funl.Value{
				{
					Kind: funl.BoolValue,
					Data: false,
				},
				{
					Kind: funl.StringValue,
					Data: err.Error(),
				},
				{
					Kind: funl.StringValue,
					Data: "",
				},
			}
			return funl.MakeListOfValues(frame, values)
		}
		values := []funl.Value{
			{
				Kind: funl.BoolValue,
				Data: true,
			},
			{
				Kind: funl.StringValue,
				Data: "",
			},
			{
				Kind: funl.OpaqueValue,
				Data: &OpaqueKivaDB{db: db},
			},
		}
		return funl.MakeListOfValues(frame, values)
	}
}
