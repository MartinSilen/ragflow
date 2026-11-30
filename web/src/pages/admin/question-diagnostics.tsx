import { QuestionDiagnosticDetails } from '@/components/question-diagnostics/details';
import { Button } from '@/components/ui/button';
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
  DialogTrigger,
} from '@/components/ui/dialog';
import { Input } from '@/components/ui/input';
import { RAGFlowPagination } from '@/components/ui/ragflow-pagination';
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@/components/ui/table';
import { AdminQuestionDiagnostic } from '@/interfaces/database/question-diagnostic';
import {
  AdminRetrievalRequest,
  getAdminQuestionDiagnostic,
  getRetrievalRequest,
  listQuestionDiagnostics,
  listRetrievalRequests,
} from '@/services/admin-service';
import { useQuery } from '@tanstack/react-query';
import dayjs from 'dayjs';
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs';
import { ChangeEvent, FormEvent, useState } from 'react';
import { useTranslation } from 'react-i18next';

const AdminQuestionDiagnosticKeys = {
  list: (page: number, pageSize: number, userId: string) =>
    ['admin', 'question-diagnostics', page, pageSize, userId] as const,
  detail: (sessionId: string, questionId: string) =>
    ['admin', 'question-diagnostic', sessionId, questionId] as const,
};

enum DiagnosticsTab {
  Questions = 'diagnostics',
  Retrieval = 'retrieval',
}

export default function AdminQuestionDiagnostics() {
  const { t } = useTranslation();
  return (
    <Tabs
      defaultValue={DiagnosticsTab.Questions}
      className="flex h-full min-h-0 flex-col"
    >
      <TabsList className="shrink-0 self-start">
        <TabsTrigger value={DiagnosticsTab.Questions}>
          {t('questionDiagnostics.title')}
        </TabsTrigger>
        <TabsTrigger value={DiagnosticsTab.Retrieval}>
          {t('questionDiagnostics.retrievalRequests')}
        </TabsTrigger>
      </TabsList>
      <TabsContent
        value={DiagnosticsTab.Questions}
        className="min-h-0 flex-1 overflow-auto"
      >
        <QuestionDiagnosticsList />
      </TabsContent>
      <TabsContent
        value={DiagnosticsTab.Retrieval}
        className="min-h-0 flex-1 overflow-auto"
      >
        <RetrievalRequestsList />
      </TabsContent>
    </Tabs>
  );
}

function QuestionDiagnosticsList() {
  const { t } = useTranslation();
  const [pagination, setPagination] = useState({ page: 1, pageSize: 20 });
  const [userFilter, setUserFilter] = useState('');
  const [userId, setUserId] = useState('');
  const { page, pageSize } = pagination;
  const { data, isPending, isError } = useQuery({
    queryKey: AdminQuestionDiagnosticKeys.list(page, pageSize, userId),
    queryFn: ({ signal }) =>
      listQuestionDiagnostics({ page, pageSize, userId }, signal),
    retry: false,
    gcTime: 0,
  });

  function handleFilter(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setUserId(userFilter.trim());
    setPagination({ page: 1, pageSize });
  }

  function handleFilterChange(event: ChangeEvent<HTMLInputElement>) {
    setUserFilter(event.target.value);
  }

  function handlePageChange(page: number, pageSize: number) {
    setPagination({ page, pageSize });
  }

  return (
    <section className="flex h-full min-w-0 flex-col gap-4 overflow-auto">
      <h1 className="text-xl font-semibold">
        {t('questionDiagnostics.title')}
      </h1>
      <form
        onSubmit={handleFilter}
        className="flex flex-wrap items-center gap-2"
      >
        <Input
          aria-label={t('questionDiagnostics.filter')}
          placeholder={t('questionDiagnostics.userId')}
          name="userId"
          value={userFilter}
          onChange={handleFilterChange}
          className="w-72 max-w-full"
        />
        <Button type="submit">{t('common.search')}</Button>
      </form>
      {isPending && <p role="status">{t('questionDiagnostics.loading')}</p>}
      {isError && <p role="alert">{t('questionDiagnostics.loadError')}</p>}
      {data?.rows.length === 0 && <p>{t('common.noData')}</p>}
      {Boolean(data?.rows.length) && (
        <Table className="table-fixed">
          <TableHeader>
            <TableRow>
              <TableHead className="w-[22%]">
                {t('questionDiagnostics.userId')}
              </TableHead>
              <TableHead className="w-[34%]">
                {t('questionDiagnostics.question')}
              </TableHead>
              <TableHead>{t('questionDiagnostics.findingLabel')}</TableHead>
              <TableHead className="w-48 text-right">
                {t('common.action')}
              </TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            {data?.rows.map((row) => (
              <DiagnosticTableRow
                key={`${row.session_id}/${row.question_id}`}
                row={row}
              />
            ))}
          </TableBody>
        </Table>
      )}
      {Boolean(data?.total) && (
        <RAGFlowPagination
          current={page}
          pageSize={pageSize}
          total={data?.total}
          onChange={handlePageChange}
        />
      )}
    </section>
  );
}

const RetrievalRequestKeys = {
  list: (page: number, pageSize: number, id: string) =>
    ['admin', 'retrieval-requests', page, pageSize, id] as const,
  detail: (id: string) => ['admin', 'retrieval-request', id] as const,
};

function RetrievalRequestsList() {
  const { t } = useTranslation();
  const [pagination, setPagination] = useState({ page: 1, pageSize: 20 });
  const [idInput, setIdInput] = useState('');
  const [requestId, setRequestId] = useState('');
  const { page, pageSize } = pagination;
  const { data, isPending, isError } = useQuery({
    queryKey: RetrievalRequestKeys.list(page, pageSize, requestId),
    queryFn: ({ signal }) =>
      listRetrievalRequests(
        { page, pageSize, id: requestId || undefined },
        signal,
      ),
    retry: false,
    gcTime: 0,
  });

  function handleFilter(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setRequestId(idInput.trim());
    setPagination({ page: 1, pageSize });
  }
  function handleIDChange(event: ChangeEvent<HTMLInputElement>) {
    setIdInput(event.target.value);
  }
  function handlePageChange(page: number, pageSize: number) {
    setPagination({ page, pageSize });
  }

  return (
    <div className="flex min-w-0 flex-col gap-4 overflow-auto pt-4">
      <h1 className="text-xl font-semibold">
        {t('questionDiagnostics.retrievalRequests')}
      </h1>
      <form
        onSubmit={handleFilter}
        className="flex flex-wrap items-center gap-2"
      >
        <Input
          aria-label={t('questionDiagnostics.requestId')}
          placeholder={t('questionDiagnostics.requestId')}
          value={idInput}
          onChange={handleIDChange}
          className="w-96 max-w-full"
        />
        <Button type="submit">{t('common.search')}</Button>
      </form>
      {isPending && <p role="status">{t('questionDiagnostics.loading')}</p>}
      {isError && <p role="alert">{t('questionDiagnostics.loadError')}</p>}
      {data?.rows.length === 0 && <p>{t('common.noData')}</p>}
      {Boolean(data?.rows.length) && (
        <Table className="table-fixed">
          <TableHeader>
            <TableRow>
              <TableHead className="w-[22%]">
                {t('questionDiagnostics.requestId')}
              </TableHead>
              <TableHead className="w-[18%]">
                {t('questionDiagnostics.userId')}
              </TableHead>
              <TableHead className="w-[34%]">
                {t('questionDiagnostics.question')}
              </TableHead>
              <TableHead>{t('questionDiagnostics.chunks')}</TableHead>
              <TableHead className="w-48 text-right">
                {t('common.action')}
              </TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            {data?.rows.map((row) => (
              <RetrievalRequestRow key={row.id} row={row} />
            ))}
          </TableBody>
        </Table>
      )}
      {Boolean(data?.total) && (
        <RAGFlowPagination
          current={page}
          pageSize={pageSize}
          total={data?.total}
          onChange={handlePageChange}
        />
      )}
    </div>
  );
}

function RetrievalRequestRow({ row }: { row: AdminRetrievalRequest }) {
  return (
    <TableRow>
      <TableCell className="break-all">{row.id}</TableCell>
      <TableCell className="break-all">{row.user_id || '—'}</TableCell>
      <TableCell>
        <span className="line-clamp-2 break-words">{row.question || '—'}</span>
      </TableCell>
      <TableCell>{row.chunk_count}</TableCell>
      <TableCell className="text-right">
        <RetrievalRequestDialog row={row} />
      </TableCell>
    </TableRow>
  );
}

function RetrievalRequestDialog({ row }: { row: AdminRetrievalRequest }) {
  const { t } = useTranslation();
  const [open, setOpen] = useState(false);
  const { data, isPending, isError } = useQuery({
    queryKey: RetrievalRequestKeys.detail(row.id),
    queryFn: ({ signal }) => getRetrievalRequest(row.id, signal),
    enabled: open,
    retry: false,
    gcTime: 0,
  });
  function handleOpenChange(nextOpen: boolean) {
    setOpen(nextOpen);
  }
  // Positions in a saved API response are immutable, including chunks without an ID.
  const chunkRows =
    data?.chunks?.map((chunk, position) => ({
      chunk,
      key: `${data.id}:${position}`,
    })) ?? [];

  return (
    <Dialog open={open} onOpenChange={handleOpenChange}>
      <DialogTrigger asChild>
        <Button variant="ghost" size="sm">
          {t('questionDiagnostics.viewChunks')}
        </Button>
      </DialogTrigger>
      <DialogContent className="max-h-[85vh] overflow-y-auto">
        <DialogHeader>
          <DialogTitle>
            {t('questionDiagnostics.retrievalRequests')}
          </DialogTitle>
          <DialogDescription className="break-all">{row.id}</DialogDescription>
        </DialogHeader>
        <p className="whitespace-pre-wrap break-words">{row.question}</p>
        <p className="break-all text-sm text-text-secondary">
          {t('questionDiagnostics.userId')}: {row.user_id || '—'}
        </p>
        <p className="break-all text-sm text-text-secondary">
          {t('questionDiagnostics.datasets')}:{' '}
          {row.dataset_ids?.join(', ') || '—'}
        </p>
        {row.created_at && (
          <p className="text-sm text-text-secondary">
            {dayjs(row.created_at).format('YYYY-MM-DD HH:mm:ss')}
          </p>
        )}
        {isPending && <p role="status">{t('questionDiagnostics.loading')}</p>}
        {isError && <p role="alert">{t('questionDiagnostics.loadError')}</p>}
        {data && chunkRows.length === 0 && (
          <p>{t('questionDiagnostics.noChunks')}</p>
        )}
        {chunkRows.map(({ chunk, key }) => (
          <RetrievedChunk key={key} chunk={chunk} />
        ))}
      </DialogContent>
    </Dialog>
  );
}

function RetrievedChunk({ chunk }: { chunk: Record<string, unknown> }) {
  const { t } = useTranslation();
  const documentId = chunk.document_id ?? chunk.doc_id;
  const documentName = chunk.document_keyword ?? chunk.docnm_kwd;
  const datasetId = chunk.dataset_id ?? chunk.kb_id;
  const content = chunk.content ?? chunk.content_with_weight;
  return (
    <article className="rounded-lg border border-border-button p-4">
      <div className="mb-2 flex min-w-0 flex-wrap gap-x-4 gap-y-1 break-all text-sm text-text-secondary">
        <span>
          {t('questionDiagnostics.chunk')}: {String(chunk.id ?? '—')}
        </span>
        <span>
          {t('questionDiagnostics.document')}:{' '}
          {String(documentName ?? documentId ?? '—')}
        </span>
        <span>
          {t('questionDiagnostics.dataset')}: {String(datasetId ?? '—')}
        </span>
        {chunk.similarity != null && (
          <span>
            {t('questionDiagnostics.similarity')}: {String(chunk.similarity)}
          </span>
        )}
      </div>
      <p className="whitespace-pre-wrap break-words">
        {String(content ?? '—')}
      </p>
    </article>
  );
}

function DiagnosticTableRow({ row }: { row: AdminQuestionDiagnostic }) {
  const { t } = useTranslation();
  const { diagnostic } = row;

  return (
    <TableRow>
      <TableCell className="break-all">{row.user_id || '—'}</TableCell>
      <TableCell>
        <span className="line-clamp-2 break-words">{row.question || '—'}</span>
      </TableCell>
      <TableCell className="break-words">
        {t(`questionDiagnostics.finding.${diagnostic.finding}`, {
          defaultValue: diagnostic.finding,
        })}
      </TableCell>
      <TableCell className="text-right">
        <AdminDiagnosticDialog row={row} />
      </TableCell>
    </TableRow>
  );
}

function AdminDiagnosticDialog({ row }: { row: AdminQuestionDiagnostic }) {
  const { t } = useTranslation();
  const [open, setOpen] = useState(false);
  const { data, isPending, isError } = useQuery({
    queryKey: AdminQuestionDiagnosticKeys.detail(
      row.session_id,
      row.question_id,
    ),
    queryFn: ({ signal }) =>
      getAdminQuestionDiagnostic(row.session_id, row.question_id, signal),
    enabled: open,
    retry: false,
    gcTime: 0,
  });

  return (
    <Dialog open={open} onOpenChange={setOpen}>
      <DialogTrigger asChild>
        <Button
          variant="ghost"
          size="sm"
          className="max-w-full whitespace-normal"
        >
          {t('questionDiagnostics.view')}
        </Button>
      </DialogTrigger>
      <DialogContent className="max-h-[85vh] overflow-y-auto">
        <DialogHeader>
          <DialogTitle>{t('questionDiagnostics.title')}</DialogTitle>
          <DialogDescription>
            {t('questionDiagnostics.description')}
          </DialogDescription>
        </DialogHeader>
        {row.question && (
          <p className="whitespace-pre-wrap break-words">{row.question}</p>
        )}
        {isPending && <p role="status">{t('questionDiagnostics.loading')}</p>}
        {isError && <p role="alert">{t('questionDiagnostics.loadError')}</p>}
        {data && <QuestionDiagnosticDetails diagnostic={data} />}
      </DialogContent>
    </Dialog>
  );
}
