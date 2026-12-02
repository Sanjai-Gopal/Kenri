//go:build js && wasm

package main

import (
	"encoding/json"
	"syscall/js"

	"github.com/SynthReaper/Kenri/packages/engine"
)

func main() {
	js.Global().Set("kenriEvaluate", js.FuncOf(func(_ js.Value, args []js.Value) any {
		if len(args) < 3 {
			return `{"error":"expected (rulepackJson, inputsJson, asOf)"}`
		}
		var rp engine.Rulepack
		if err := json.Unmarshal([]byte(args[0].String()), &rp); err != nil {
			return `{"error":"invalid rulepack json"}`
		}
		var in engine.Inputs
		if err := json.Unmarshal([]byte(args[1].String()), &in); err != nil {
			return `{"error":"invalid inputs json"}`
		}
		dec, err := engine.Evaluate(&rp, in, args[2].String(), engine.Options{})
		if err != nil {
			return `{"error":"evaluation failed"}`
		}
		out, _ := json.Marshal(dec)
		return string(out)
	}))
	select {}
}
