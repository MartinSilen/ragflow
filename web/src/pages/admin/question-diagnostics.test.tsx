import { listQuestionDiagnostics } from '@/services/admin-service';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { fireEvent, render, screen, waitFor } from '@testing-library/react';
import AdminQuestionDiagnostics from './question-diagnostics';

jest.mock('@/services/admin-service', () => ({
  listQuestionDiagnostics: jest.fn(),
}));
jest.mock('react-i18next', () => ({
  useTranslation: () => ({ t: (key: string) => key }),
}));
jest.mock('@/components/ui/ragflow-pagination', () => ({
  RAGFlowPagination: () => null,
}));

it('shows diagnostics across users and forwards the selected user filter', async () => {
  const listDiagnostics = jest.mocked(listQuestionDiagnostics);
  listDiagnostics.mockResolvedValueOnce({
    total: 1,
    rows: [
      {
        chat_id: 'chat',
        user_id: 'another-user',
        session_id: 'session',
        question_id: 'question',
        question: 'A saved question',
        diagnostic: {
          session_id: 'session',
          question_id: 'question',
          finding: 'search_failed',
          answer: 'failed',
          search: 'failed',
          search_chunks: 0,
          selected_chunks: 0,
          selected_expected_chunks: 0,
          scope: {
            state: 'unknown',
            dataset_ids: ['kb'],
            expected_document_ids: [],
          },
        },
      },
    ],
  });
  listDiagnostics.mockResolvedValueOnce({ total: 0, rows: [] });
  const client = new QueryClient();
  render(
    <QueryClientProvider client={client}>
      <AdminQuestionDiagnostics />
    </QueryClientProvider>,
  );

  expect(await screen.findByText('A saved question')).toBeInTheDocument();
  fireEvent.click(
    screen.getByRole('button', { name: 'questionDiagnostics.view' }),
  );
  expect(
    await screen.findByText('questionDiagnostics.search.failed'),
  ).toBeInTheDocument();
  fireEvent.keyDown(screen.getByRole('dialog'), { key: 'Escape' });
  await waitFor(() =>
    expect(screen.queryByRole('dialog')).not.toBeInTheDocument(),
  );
  fireEvent.change(
    screen.getByRole('textbox', { name: 'questionDiagnostics.filter' }),
    {
      target: { value: 'missing-user' },
    },
  );
  fireEvent.click(screen.getByRole('button', { name: 'common.search' }));
  expect(await screen.findByText('common.noData')).toBeInTheDocument();
  expect(listDiagnostics).toHaveBeenLastCalledWith(
    { userId: 'missing-user', page: 1, pageSize: 20 },
    expect.any(AbortSignal),
  );
});
