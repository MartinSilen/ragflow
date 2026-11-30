// diagnostics-pilot classifies JSONL evidence or runs the documented control cases.
package main

import (
	"bufio"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"

	"ragflow/internal/diagnostics"
)

type inputCase struct {
	CaseID   string               `json:"case_id"`
	Question string               `json:"question"`
	Evidence diagnostics.Evidence `json:"evidence"`
}

type outputCase struct {
	CaseID    string            `json:"case_id"`
	Question  string            `json:"question"`
	Cause     diagnostics.Cause `json:"cause"`
	Reason    string            `json:"reason"`
	Reference string            `json:"reference"`
	NextCheck string            `json:"next_check"`
}

func main() {
	input := flag.String("input", "", "JSONL input file, or - to read stdin; omit for control cases")
	flag.Parse()

	var cases []inputCase
	var err error
	if *input == "" {
		cases = controlCases()
	} else {
		var reader io.Reader = os.Stdin
		if *input != "-" {
			file, openErr := os.Open(*input)
			if openErr != nil {
				fatal(openErr)
			}
			defer file.Close()
			reader = file
		}
		cases, err = readJSONL(reader)
		if err != nil {
			fatal(err)
		}
	}

	writer := bufio.NewWriter(os.Stdout)
	encoder := json.NewEncoder(writer)
	for _, c := range cases {
		result := diagnostics.Classify(c.Evidence)
		if err := encoder.Encode(outputCase{CaseID: c.CaseID, Question: c.Question, Cause: result.Cause, Reason: result.Reason, Reference: result.Reference, NextCheck: result.NextCheck}); err != nil {
			fatal(err)
		}
	}
	if err := writer.Flush(); err != nil {
		fatal(err)
	}
}

func readJSONL(r io.Reader) ([]inputCase, error) {
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 4096), 4*1024*1024)
	var rows []inputCase
	line := 0
	for scanner.Scan() {
		line++
		var row inputCase
		if err := json.Unmarshal(scanner.Bytes(), &row); err != nil {
			return nil, fmt.Errorf("JSONL line %d: %w", line, err)
		}
		if row.CaseID == "" {
			return nil, fmt.Errorf("JSONL line %d: case_id is required", line)
		}
		rows = append(rows, row)
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return rows, nil
}

func controlCases() []inputCase {
	ref := func(anchor string) string { return "docs/fork/tasks/005-pilot.md#" + anchor }
	return []inputCase{
		{"C-01", "Где посмотреть статус заказа?", diagnostics.Evidence{InitialSufficiency: diagnostics.SufficiencyYes, Outcome: "no_answer", SourceReference: ref("control-evidence-c-01")}},
		{"C-02", "Как отменить заказ?", diagnostics.Evidence{InitialSufficiency: diagnostics.SufficiencyNo, RepeatSufficiency: diagnostics.SufficiencyYes, RepeatOnlyMatch: true, SourceReference: ref("control-evidence-c-02")}},
		{"C-03", "Как изменить адрес доставки?", diagnostics.Evidence{SourceState: diagnostics.SourceUnindexed, SourceReference: ref("control-evidence-c-03")}},
		{"C-04", "Где найти правила возврата?", diagnostics.Evidence{SourceState: diagnostics.SourceUnavailable, SourceReference: ref("control-evidence-c-04")}},
		{"C-05", "Сколько дней на возврат?", diagnostics.Evidence{SourceState: diagnostics.SourceIndexed, MissingInformation: "срок возврата товара", SourceReference: ref("control-evidence-c-05")}},
		{"C-06", "Есть ли доставка в регион?", diagnostics.Evidence{ModelFailure: "timeout", InitialSufficiency: diagnostics.SufficiencyNo, SourceReference: ref("control-evidence-c-06")}},
		{"C-07", "Можно ли оплатить картой?", diagnostics.Evidence{ModelFailure: "error", InitialSufficiency: diagnostics.SufficiencyYes, Outcome: "no_answer", SourceReference: ref("control-evidence-c-07")}},
		{"C-08", "Как получить чек?", diagnostics.Evidence{InitialSufficiency: diagnostics.SufficiencyUnknown, RepeatSufficiency: diagnostics.SufficiencyUnknown}},
		{"C-09", "Как восстановить пароль?", diagnostics.Evidence{InitialSufficiency: diagnostics.SufficiencyYes, Outcome: "error", SourceReference: ref("control-evidence-c-09")}},
	}
}

func fatal(err error) {
	fmt.Fprintln(os.Stderr, err)
	os.Exit(2)
}
