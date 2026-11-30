// Package diagnostics classifies explicitly evidenced retrieval and answer outcomes.
package diagnostics

// Sufficiency is a human- or model-supplied assessment. This package does not
// invoke a model or infer sufficiency from chunk counts.
type Sufficiency string

const (
	SufficiencyYes     Sufficiency = "yes"
	SufficiencyNo      Sufficiency = "no"
	SufficiencyUnknown Sufficiency = "unknown"
)

type SourceState string

const (
	SourceUnavailable SourceState = "unavailable" // explicitly checked and not accessible/connected
	SourceUnindexed   SourceState = "unindexed"   // accessible source, explicitly confirmed not indexed
	SourceIndexed     SourceState = "indexed"
)

type Cause string

const (
	CauseAnswerLogic       Cause = "answer_logic"
	CauseRetrieval         Cause = "retrieval"
	CauseIndexing          Cause = "indexing"
	CauseSourceUnavailable Cause = "source_unavailable"
	CauseKnowledgeGap      Cause = "knowledge_gap"
	CauseModelTimeout      Cause = "model_timeout"
	CauseModelError        Cause = "model_error"
	CauseUnconfirmed       Cause = "unconfirmed"
)

type Evidence struct {
	InitialSufficiency Sufficiency `json:"initial_sufficiency"`
	RepeatSufficiency  Sufficiency `json:"repeat_sufficiency"`
	Outcome            string      `json:"outcome"`           // answered, no_answer, or error
	ModelFailure       string      `json:"model_failure"`     // timeout or error; takes priority over all other evidence
	RepeatOnlyMatch    bool        `json:"repeat_only_match"` // evidence that the relevant material is present only on repeated search
	SourceState        SourceState `json:"source_state"`
	SourceReference    string      `json:"source_reference"`    // stable link to the exact log, source, or corpus inspected
	MissingInformation string      `json:"missing_information"` // exact fact/content absent from the directly inspected authoritative corpus
}

type Result struct {
	Cause     Cause
	Reason    string
	Reference string
	NextCheck string
}

// Classify applies deterministic rules to supplied evidence. Unknown or
// incomplete facts stay unconfirmed; a knowledge gap requires direct corpus evidence.
func Classify(e Evidence) Result {
	r := Result{Cause: CauseUnconfirmed, Reason: "причина не подтверждена имеющимися данными", Reference: e.SourceReference, NextCheck: "проверить исходные чанки, логи прогона и доступность источника"}
	if e.ModelFailure == "timeout" && e.SourceReference != "" {
		return Result{Cause: CauseModelTimeout, Reason: "зафиксирован таймаут вызова модели", Reference: e.SourceReference, NextCheck: "проверить длительность вызова, лимиты и логи провайдера"}
	}
	if e.ModelFailure == "error" && e.SourceReference != "" {
		return Result{Cause: CauseModelError, Reason: "зафиксирована ошибка вызова модели", Reference: e.SourceReference, NextCheck: "проверить текст ошибки, провайдера и параметры вызова"}
	}
	if e.SourceState == SourceUnavailable && e.SourceReference != "" {
		return Result{Cause: CauseSourceUnavailable, Reason: "источник проверен и недоступен или не подключён", Reference: e.SourceReference, NextCheck: "подключить источник и повторить проверку"}
	}
	if e.SourceState == SourceUnindexed && e.SourceReference != "" {
		return Result{Cause: CauseIndexing, Reason: "источник доступен, но проверка подтвердила отсутствие индекса", Reference: e.SourceReference, NextCheck: "проверить статус индексации и повторить поиск"}
	}
	if e.SourceState == SourceIndexed && e.MissingInformation != "" && e.SourceReference != "" {
		return Result{Cause: CauseKnowledgeGap, Reason: "при прямой проверке проиндексированного корпуса не найдено: " + e.MissingInformation, Reference: e.SourceReference, NextCheck: "добавить указанную информацию в корпус и переиндексировать"}
	}
	if e.InitialSufficiency == SufficiencyYes && e.Outcome == "no_answer" && e.SourceReference != "" {
		return Result{Cause: CauseAnswerLogic, Reason: "исходных чанков достаточно, но прогон завершился без ответа", Reference: e.SourceReference, NextCheck: "проверить промпт, сбор контекста и логику ответа"}
	}
	if e.InitialSufficiency == SufficiencyNo && e.RepeatSufficiency == SufficiencyYes && e.RepeatOnlyMatch && e.SourceReference != "" {
		return Result{Cause: CauseRetrieval, Reason: "достаточный материал найден только при повторном поиске", Reference: e.SourceReference, NextCheck: "проверить параметры поиска, фильтры и переформулировку запроса"}
	}
	return r
}
