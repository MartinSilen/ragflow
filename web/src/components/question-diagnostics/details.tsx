import { QuestionDiagnostic } from '@/interfaces/database/question-diagnostic';
import { useTranslation } from 'react-i18next';

export function QuestionDiagnosticDetails({
  diagnostic,
}: {
  diagnostic: QuestionDiagnostic;
}) {
  const { t } = useTranslation();
  const { scope } = diagnostic;
  const rows = [
    ['questionId', diagnostic.question_id],
    ['sessionId', diagnostic.session_id],
    [
      'scopeLabel',
      t(`questionDiagnostics.scope.${scope.state}`, {
        defaultValue: scope.state,
      }),
    ],
    [
      'reason',
      scope.empty_reason &&
        t(`questionDiagnostics.reasonValue.${scope.empty_reason}`, {
          defaultValue: scope.empty_reason,
        }),
    ],
    ['datasets', scope.dataset_ids?.join(', ')],
    ['expectedDocuments', scope.expected_document_ids?.join(', ')],
    ['readableDocuments', scope.readable_expected_document_ids?.join(', ')],
    [
      'searchLabel',
      t(`questionDiagnostics.search.${diagnostic.search}`, {
        defaultValue: diagnostic.search,
      }),
    ],
    ['searchDocuments', diagnostic.search_document_count],
    ['searchChunks', diagnostic.search_chunks],
    ['selectedChunks', diagnostic.selected_chunks],
    ['selectedExpectedChunks', diagnostic.selected_expected_chunks],
    [
      'answerLabel',
      t(`questionDiagnostics.answer.${diagnostic.answer}`, {
        defaultValue: diagnostic.answer,
      }),
    ],
  ] as const;

  return (
    <div className="space-y-4">
      <p className="rounded-md bg-bg-card p-3 font-medium text-text-primary">
        {t(`questionDiagnostics.finding.${diagnostic.finding}`, {
          defaultValue: diagnostic.finding,
        })}
      </p>
      <dl className="grid grid-cols-[minmax(0,1fr)_minmax(0,1.4fr)] gap-x-4 gap-y-2 text-sm">
        {rows.map(([label, value]) =>
          value != null && value !== '' ? (
            <DiagnosticRow
              key={label}
              label={t(`questionDiagnostics.${label}`)}
              value={value}
            />
          ) : null,
        )}
      </dl>
    </div>
  );
}

function DiagnosticRow({
  label,
  value,
}: {
  label: string;
  value: string | number;
}) {
  return (
    <>
      <dt className="break-words text-text-secondary">{label}</dt>
      <dd className="break-all text-text-primary">{value}</dd>
    </>
  );
}
