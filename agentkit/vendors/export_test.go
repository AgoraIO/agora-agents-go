package vendors

import "testing"

// AddGeminiLiveModelAliasForTest registers alias as an alias row of target in
// the Gemini Live model table for the duration of t.
func AddGeminiLiveModelAliasForTest(t *testing.T, alias, target string) {
	t.Helper()
	if _, ok := geminiLiveModels[target]; !ok {
		t.Fatalf("alias target %q is not in geminiLiveModels", target)
	}
	geminiLiveModelAliases[alias] = target
	t.Cleanup(func() { delete(geminiLiveModelAliases, alias) })
}
