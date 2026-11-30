import {
  DiagnosticChunk,
  QuestionDiagnostic,
} from '@/interfaces/database/question-diagnostic';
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
      {diagnostic.evidence?.search_chunks !== undefined && (
        <DiagnosticEvidence
          title={t('questionDiagnostics.searchEvidence')}
          chunks={diagnostic.evidence.search_chunks}
        />
      )}
      {diagnostic.evidence?.prompt_chunks !== undefined && (
        <DiagnosticEvidence
          title={t('questionDiagnostics.promptEvidence')}
          chunks={diagnostic.evidence.prompt_chunks}
        />
      )}
    </div>
  );
}

function DiagnosticEvidence({
  title,
  chunks,
}: {
  title: string;
  chunks: DiagnosticChunk[];
}) {
  const { t } = useTranslation();
  return (
    <section className="space-y-2">
      <h3 className="font-medium text-text-primary">{title}</h3>
      {chunks.length === 0 ? (
        <p className="text-sm text-text-secondary">
          {t('questionDiagnostics.noEvidenceChunks')}
        </p>
      ) : (
        chunks.map((chunk, index) => (
          <DiagnosticEvidenceChunk
            key={chunk.id ?? `${chunk.document_id ?? 'chunk'}-${index}`}
            chunk={chunk}
          />
        ))
      )}
    </section>
  );
}

function DiagnosticEvidenceChunk({ chunk }: { chunk: DiagnosticChunk }) {
  const { t } = useTranslation();
  if (chunk.restricted) {
    return (
      <p className="rounded-md border border-border-button p-3 text-sm text-text-secondary">
        {t('questionDiagnostics.restrictedChunk')}
      </p>
    );
  }
  return (
    <article className="space-y-2 rounded-md border border-border-button p-3 text-sm">
      <dl className="grid grid-cols-[minmax(0,1fr)_minmax(0,1.4fr)] gap-x-4 gap-y-1">
        {chunk.id && (
          <DiagnosticRow
            label={t('questionDiagnostics.chunkId')}
            value={chunk.id}
          />
        )}
        {chunk.document_name && (
          <DiagnosticRow
            label={t('questionDiagnostics.document')}
            value={chunk.document_name}
          />
        )}
        {chunk.document_id && (
          <DiagnosticRow
            label={t('questionDiagnostics.documentId')}
            value={chunk.document_id}
          />
        )}
        {chunk.dataset_id && (
          <DiagnosticRow
            label={t('questionDiagnostics.dataset')}
            value={chunk.dataset_id}
          />
        )}
        {chunk.similarity != null && (
          <DiagnosticRow
            label={t('questionDiagnostics.similarity')}
            value={chunk.similarity}
          />
        )}
      </dl>
      {chunk.content != null && (
        <p className="whitespace-pre-wrap break-words">{chunk.content}</p>
      )}
    </article>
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
