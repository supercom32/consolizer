package constants

import "testing"

/*
TestIsContractKeyName is a test which allows you to verify the key-name lookup against names that are and are not in
the contract, and that the listing is sorted and a copy.

Example:

	Expected inputs and outputs:
	    "enter", "backtab", "ctrl+a", "shift+alt+ctrl+up", "alt+backspace" -> true
	    "", "a", "Enter", "ctrl+shift+up", "not-a-key" -> false
	    GetContractKeyNames() -> sorted; changing it leaves IsContractKeyName("enter") true
*/
func TestIsContractKeyName(test *testing.T) {
	for _, name := range []string{"enter", "backtab", "ctrl+a", "shift+alt+ctrl+up", "alt+backspace"} {
		if !IsContractKeyName(name) {
			test.Errorf("%q should be a contract key name", name)
		}
	}
	for _, name := range []string{"", "a", "Enter", "ctrl+shift+up", "not-a-key"} {
		if IsContractKeyName(name) {
			test.Errorf("%q should not be a contract key name", name)
		}
	}
	names := GetContractKeyNames()
	for index := 1; index < len(names); index++ {
		if names[index-1] >= names[index] {
			test.Fatalf("the names are not sorted at %d: %q, %q", index, names[index-1], names[index])
		}
	}
	for index := range names {
		names[index] = ""
	}
	if !IsContractKeyName("enter") {
		test.Errorf("changing the listing changed the contract")
	}
}
