package config

import (
	"encoding/base64"
	"encoding/json/v2"
	"reflect"
	"strings"
	"testing"
)

func parseSemantic(s string) (*Config, error) { return Parse([]byte(s)) }

func semanticJSON(t *testing.T, c *Config) string {
	t.Helper()
	v, err := SemanticTree(c)
	if err != nil {
		t.Fatal(err)
	}
	b, err := json.Marshal(v, json.Deterministic(true))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestSemanticTreePreservesCollectionPresence(t *testing.T) {
	managed, err := parseSemantic("repository:\n  topics: []\n")
	if err != nil {
		t.Fatal(err)
	}
	unmanaged, err := parseSemantic("repository:\n  has_wiki: true\n")
	if err != nil {
		t.Fatal(err)
	}
	if semanticJSON(t, managed) == semanticJSON(t, unmanaged) {
		t.Fatal("empty managed collection must differ from omitted collection")
	}
}

func TestSemanticTreeDomainNormalization(t *testing.T) {
	a, err := parseSemantic("repository:\n  topics: [z, a]\nactions:\n  variables:\n    foo: bar\ncustom_properties:\n  tags: [z, a]\nlabels:\n  L:\n    color: AABBCC\n")
	if err != nil {
		t.Fatal(err)
	}
	b, err := parseSemantic("repository:\n  topics: [a, z]\nactions:\n  variables:\n    FOO: bar\ncustom_properties:\n  tags: [a, z]\nlabels:\n  l:\n    color: aabbcc\n")
	if err != nil {
		t.Fatal(err)
	}
	if semanticJSON(t, a) != semanticJSON(t, b) {
		t.Fatal("equivalent unordered and case-insensitive values differ")
	}

	oidc1, err := parseSemantic("actions:\n  oidc:\n    include_claim_keys: [sub, repository]\n")
	if err != nil {
		t.Fatal(err)
	}
	oidc2, err := parseSemantic("actions:\n  oidc:\n    include_claim_keys: [repository, sub]\n")
	if err != nil {
		t.Fatal(err)
	}
	if semanticJSON(t, oidc1) == semanticJSON(t, oidc2) {
		t.Fatal("OIDC claim order is meaningful")
	}
}

func TestSemanticTreeRulesetDefaultsAndNilSlices(t *testing.T) {
	a, err := parseSemantic("rulesets:\n  main:\n    enforcement: active\n    rules:\n      - type: update\n        parameters:\n          update_allows_fetch_and_merge: false\n")
	if err != nil {
		t.Fatal(err)
	}
	b, err := parseSemantic("rulesets:\n  main:\n    enforcement: active\n    rules: []\n")
	if err != nil {
		t.Fatal(err)
	}
	// The rules themselves differ, but the model must represent a nil rules
	// slice and an empty rules slice identically when the containing ruleset is
	// otherwise equal.
	aRules := (*a.Rulesets)["main"]
	bRules := (*b.Rulesets)["main"]
	aRules.Rules = nil
	bRules.Rules = []Rule{}
	aRules.BypassActors = nil
	bRules.BypassActors = []BypassActor{}
	if !reflect.DeepEqual(semanticJSON(t, &Config{Rulesets: &map[string]Ruleset{"main": aRules}}), semanticJSON(t, &Config{Rulesets: &map[string]Ruleset{"main": bRules}})) {
		t.Fatal("nil and empty non-pointer slices should compare equally")
	}
}

func TestSemanticTreeSecretsCanonicalizationAndPresence(t *testing.T) {
	box1 := base64.StdEncoding.EncodeToString(make([]byte, 64))
	box2 := base64.StdEncoding.EncodeToString(append([]byte{1}, make([]byte, 63)...))
	for _, app := range []string{"actions", "agents", "codespaces", "dependabot"} {
		t.Run(app, func(t *testing.T) {
			a, err := parseSemantic(app + ":\n  secrets:\n    token:\n      repository: Acme/Repo\n      key_id: \"123\"\n      encrypted_value: " + box1 + "\n")
			if err != nil {
				t.Fatal(err)
			}
			b, err := parseSemantic(app + ":\n  secrets:\n    TOKEN:\n      repository: acme/repo\n      key_id: \"123\"\n      encrypted_value: " + box1 + "\n")
			if err != nil {
				t.Fatal(err)
			}
			if semanticJSON(t, a) != semanticJSON(t, b) {
				t.Fatalf("case-insensitive secret name/repository differed:\na=%s\nb=%s", semanticJSON(t, a), semanticJSON(t, b))
			}
			if !strings.Contains(semanticJSON(t, a), `"TOKEN"`) || !strings.Contains(semanticJSON(t, a), `"acme/repo"`) {
				t.Fatalf("expected canonical uppercase name and lowercase repo, got %s", semanticJSON(t, a))
			}

			c, err := parseSemantic(app + ":\n  secrets:\n    TOKEN:\n      repository: acme/repo\n      key_id: \"123\"\n      encrypted_value: " + box2 + "\n")
			if err != nil {
				t.Fatal(err)
			}
			if semanticJSON(t, a) == semanticJSON(t, c) {
				t.Fatal("distinct ciphertext must differ semantically")
			}

			empty, err := parseSemantic("repository:\n  has_wiki: true\n" + app + ":\n  secrets: {}\n")
			if err != nil {
				t.Fatal(err)
			}
			omitted, err := parseSemantic("repository:\n  has_wiki: true\n")
			if err != nil {
				t.Fatal(err)
			}
			if semanticJSON(t, empty) == semanticJSON(t, omitted) {
				t.Fatal("empty secrets map must differ from omitted secrets section")
			}
		})
	}
}
