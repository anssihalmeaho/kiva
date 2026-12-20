# kiva
FunL key-value store

## Install

1. clone FunL repository from Github: `git clone https://github.com/anssihalmeaho/funl.git`
2. add own Go module into **/extensions** directory (named for example like __kivax.go__)
3. `go get github.com/anssihalmeaho/kiva/kiva@latest`
4. make -> produces __funla__ executable where kiva and silo modules are built-in

Here's how built-in module (__kivax.go__) should be:

```Go
package extensions

import (
	"github.com/anssihalmeaho/kiva/kiva"

	"github.com/anssihalmeaho/funl/funl"
	"github.com/anssihalmeaho/funl/std"
)

func init() {
	funl.AddExtensionInitializer(initMyExtKV)
}

func convGetterKV(inGetter func(string) kiva.KVProc) func(string) std.StdFuncType {
	return func(name string) std.StdFuncType {
		return std.StdFuncType(inGetter(name))
	}
}

func initMyExtKV(interpreter *funl.Interpreter) (err error) {
	stdModuleName := "kiva"
	topFrame := funl.NewTopFrameWithInterpreter(interpreter)

	stdFuncs := []std.StdFuncInfo{
		{
			Name:   "open-kv-store",
			Getter: convGetterKV(kiva.GetOpenKVStore),
		},
		{
			Name:   "put",
			Getter: convGetterKV(kiva.GetKVPut),
		},
		{
			Name:   "get",
			Getter: convGetterKV(kiva.GetKVGet),
		},
		{
			Name:   "delete",
			Getter: convGetterKV(kiva.GetKVDelete),
		},
		{
			Name:   "close",
			Getter: convGetterKV(kiva.GetKVClose),
		},
		{
			Name:   "iterator",
			Getter: convGetterKV(kiva.GetKVIterator),
		},
		{
			Name:   "iter-key",
			Getter: convGetterKV(kiva.GetKVIterKey),
		},
		{
			Name:   "iter-value",
			Getter: convGetterKV(kiva.GetKVIterValue),
		},
		{
			Name:   "iter-error",
			Getter: convGetterKV(kiva.GetKVIterError),
		},
		{
			Name:   "iter-next",
			Getter: convGetterKV(kiva.GetKVIterNext),
		},
	}
	err = std.SetSTDFunctions(topFrame, stdModuleName, stdFuncs, interpreter)

	funl.AddFunModToNamespace("silo", kiva.SiloCode(), interpreter)
	return
}
```
