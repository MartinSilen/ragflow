package diagnostics

import "testing"

func TestControlPilotCases(t *testing.T) {
	cases := []struct {
		name     string
		evidence Evidence
		want     Cause
	}{
		{"enough initial chunks but no answer", Evidence{InitialSufficiency: SufficiencyYes, Outcome: "no_answer", SourceReference: "control://case-1"}, CauseAnswerLogic},
		{"material appears on repeat", Evidence{InitialSufficiency: SufficiencyNo, RepeatSufficiency: SufficiencyYes, RepeatOnlyMatch: true, SourceReference: "control://case-2"}, CauseRetrieval},
		{"confirmed source absent from index", Evidence{SourceState: SourceUnindexed, SourceReference: "control://case-3"}, CauseIndexing},
		{"confirmed source not connected", Evidence{SourceState: SourceUnavailable, SourceReference: "control://case-4"}, CauseSourceUnavailable},
		{"corpus checked and missing fact stated", Evidence{SourceState: SourceIndexed, MissingInformation: "срок возврата товара", SourceReference: "control://case-5#corpus-check"}, CauseKnowledgeGap},
		{"missing chunk facts do not prove knowledge gap", Evidence{InitialSufficiency: SufficiencyNo, RepeatSufficiency: SufficiencyNo, SourceReference: "control://case-6"}, CauseUnconfirmed},
		{"model timeout overrides retrieval evidence", Evidence{ModelFailure: "timeout", InitialSufficiency: SufficiencyNo, RepeatOnlyMatch: true, RepeatSufficiency: SufficiencyYes, SourceReference: "control://case-7"}, CauseModelTimeout},
		{"model error overrides enough chunks", Evidence{ModelFailure: "error", InitialSufficiency: SufficiencyYes, Outcome: "no_answer", SourceReference: "control://case-8"}, CauseModelError},
		{"unknown sufficiency remains unconfirmed", Evidence{InitialSufficiency: SufficiencyUnknown, RepeatSufficiency: SufficiencyUnknown}, CauseUnconfirmed},
		{"generic error does not imply answer logic", Evidence{InitialSufficiency: SufficiencyYes, Outcome: "error", SourceReference: "control://case-9"}, CauseUnconfirmed},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := Classify(tc.evidence)
			if got.Cause != tc.want {
				t.Fatalf("cause=%q want %q", got.Cause, tc.want)
			}
			if got.Cause != CauseUnconfirmed && got.Reference == "" {
				t.Fatal("classified case must carry an evidence reference")
			}
			if got.Cause == CauseKnowledgeGap && got.Reason == "" {
				t.Fatal("knowledge gap must identify the missing information")
			}
		})
	}
}
