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
import {
  fetchQuestionDiagnostic,
  QuestionDiagnosticRequest,
} from '@/services/next-chat-service';
import { useQuery } from '@tanstack/react-query';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';

const QuestionDiagnosticKeys = {
  detail: ({ chatId, sessionId, questionId }: QuestionDiagnosticRequest) =>
    ['chat', 'question-diagnostic', chatId, sessionId, questionId] as const,
};

export function QuestionDiagnosticButton(ids: QuestionDiagnosticRequest) {
  const [open, setOpen] = useState(false);
  const { t } = useTranslation();

  return (
    <Dialog open={open} onOpenChange={setOpen}>
      <DialogTrigger asChild>
        <Button
          variant="ghost"
          size="sm"
          className="self-end text-text-secondary"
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
        {open && <DiagnosticResult {...ids} />}
      </DialogContent>
    </Dialog>
  );
}

function DiagnosticResult(ids: QuestionDiagnosticRequest) {
  const { t } = useTranslation();
  const { data, isPending, isError } = useQuery({
    queryKey: QuestionDiagnosticKeys.detail(ids),
    queryFn: ({ signal }) => fetchQuestionDiagnostic(ids, signal),
    retry: false,
    gcTime: 0,
  });

  if (isPending) return <p role="status">{t('questionDiagnostics.loading')}</p>;
  if (isError) return <p role="alert">{t('questionDiagnostics.loadError')}</p>;
  if (!data) return <p>{t('questionDiagnostics.unavailable')}</p>;
  return <QuestionDiagnosticDetails diagnostic={data} />;
}
