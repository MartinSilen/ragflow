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
import { listQuestionDiagnostics } from '@/services/admin-service';
import { useQuery } from '@tanstack/react-query';
import { ChangeEvent, FormEvent, useState } from 'react';
import { useTranslation } from 'react-i18next';

const AdminQuestionDiagnosticKeys = {
  list: (page: number, pageSize: number, userId: string) =>
    ['admin', 'question-diagnostics', page, pageSize, userId] as const,
};

export default function AdminQuestionDiagnostics() {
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
        <Dialog>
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
            <QuestionDiagnosticDetails diagnostic={diagnostic} />
          </DialogContent>
        </Dialog>
      </TableCell>
    </TableRow>
  );
}
