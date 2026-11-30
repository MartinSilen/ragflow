package main

import (
	"strings"
	"testing"
)

func TestReadJSONL(t *testing.T) {
	rows, err := readJSONL(strings.NewReader(`{"case_id":"x","question":"q","evidence":{"initial_sufficiency":"no","repeat_sufficiency":"yes","repeat_only_match":true,"source_reference":"local://log"}}` + "\n"))
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 1 || rows[0].Evidence.InitialSufficiency != "no" || !rows[0].Evidence.RepeatOnlyMatch {
		t.Fatalf("unexpected JSONL rows: %#v", rows)
	}
}

func TestReadJSONLRequiresCaseID(t *testing.T) {
	if _, err := readJSONL(strings.NewReader(`{"question":"q","evidence":{}}`)); err == nil {
		t.Fatal("expected missing case_id to fail")
	}
}
