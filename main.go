package main

import (
	"fmt"
	"syscall/js" // Required for interacting with JavaScript
)

// main function is the entry point for the WebAssembly module.
// It keeps the Go program running so JavaScript can call its exported functions.
func main() {
	// Register the 'process' function with JavaScript, making it callable from JS.
	js.Global().Set("process", js.FuncOf(processWrapper))

	// Prevent the Go program from exiting, keeping the Wasm module alive.
	select {}
}

// processWrapper is a Go function that acts as a wrapper for the actual process logic.
// It receives arguments from JavaScript and calls the core process function.
func processWrapper(this js.Value, args []js.Value) interface{} {
	// Ensure there's at least one argument (the input string).
	if len(args) == 0 {
		fmt.Println("Error: process() expects at least one argument (a string).")
		return "Error: No input provided."
	}

	// Get the input string from the first argument provided by JavaScript.
	input := args[0].String()

	// Call the core processing logic.
	result := process(input)

	// Return the result back to JavaScript.
	return result
}

// process is the core Go function that performs some operation.
// In a real DJ app, this might involve audio processing, data manipulation, etc.
func process(input string) string {
	// Simulate some processing. For a DJ app, this could be
	// applying an effect, analyzing a beat, etc.
	processedString := fmt.Sprintf("Go processed: '%s' and added some DJ magic!", input)
	fmt.Println(processedString) // Log to Go's console (visible in browser dev tools as Wasm output)
	return processedString
}
