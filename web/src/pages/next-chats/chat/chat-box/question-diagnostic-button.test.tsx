import { fetchQuestionDiagnostic } from '@/services/next-chat-service';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { fireEvent, render, screen } from '@testing-library/react';
import { QuestionDiagnosticButton } from './question-diagnostic-button';

jest.mock('@/services/next-chat-service', () => ({
  fetchQuestionDiagnostic: jest.fn(),
}));
jest.mock('react-i18next', () => ({
  useTranslation: () => ({ t: (key: string) => key }),
}));

const Ids = { chatId: 'chat', sessionId: 'session', questionId: 'question' };

function renderButton() {
  const client = new QueryClient();
  return render(
    <QueryClientProvider client={client}>
      <QuestionDiagnosticButton {...Ids} />
    </QueryClientProvider>,
  );
}

it('loads and renders the selected question only when requested', async () => {
  const fetchDiagnostic = jest.mocked(fetchQuestionDiagnostic);
  fetchDiagnostic.mockResolvedValueOnce({
    session_id: 'session',
    question_id: 'question',
    finding: 'no_matching_chunk',
    answer: 'empty_response',
    search: 'completed',
    search_chunks: 0,
    selected_chunks: 0,
    selected_expected_chunks: 0,
    scope: {
      dataset_ids: ['kb'],
      expected_document_ids: ['expected'],
      state: 'indexed',
    },
    evidence: {
      search_chunks: [
        {
          id: 'chunk-1',
          document_name: 'guide.pdf',
          content: 'Found source text.',
          similarity: 0.93,
        },
        {
          id: 'restricted-1',
          document_name: 'secret.pdf',
          content: 'Hidden content must not appear.',
          restricted: true,
        },
      ],
      prompt_chunks: [],
    },
  });
  renderButton();
  expect(fetchDiagnostic).not.toHaveBeenCalled();
  fireEvent.click(
    screen.getByRole('button', { name: 'questionDiagnostics.view' }),
  );
  expect(
    await screen.findByText('questionDiagnostics.finding.no_matching_chunk'),
  ).toBeInTheDocument();
  expect(screen.getByText('expected')).toBeInTheDocument();
  expect(screen.getByText('Found source text.')).toBeInTheDocument();
  expect(screen.getByText('guide.pdf')).toBeInTheDocument();
  expect(
    screen.getAllByText('questionDiagnostics.restrictedChunk'),
  ).toHaveLength(1);
  expect(screen.queryByText('Hidden content must not appear.')).toBeNull();
  expect(screen.queryByText('secret.pdf')).toBeNull();
  expect(
    screen.getAllByText('questionDiagnostics.noEvidenceChunks'),
  ).toHaveLength(1);
  expect(fetchDiagnostic).toHaveBeenCalledWith(Ids, expect.any(AbortSignal));
});

it('shows a message if the question has no stored diagnostics', async () => {
  jest.mocked(fetchQuestionDiagnostic).mockResolvedValueOnce(null);
  renderButton();
  fireEvent.click(
    screen.getByRole('button', { name: 'questionDiagnostics.view' }),
  );
  expect(
    await screen.findByText('questionDiagnostics.unavailable'),
  ).toBeInTheDocument();
});
