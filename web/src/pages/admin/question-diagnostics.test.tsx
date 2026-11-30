import {
  getAdminQuestionDiagnostic,
  listQuestionDiagnostics,
  listRetrievalRequests,
  getRetrievalRequest,
} from '@/services/admin-service';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { fireEvent, render, screen, waitFor } from '@testing-library/react';
import AdminQuestionDiagnostics from './question-diagnostics';

jest.mock('@/services/admin-service', () => ({
  getAdminQuestionDiagnostic: jest.fn(),
  listQuestionDiagnostics: jest.fn(),
  listRetrievalRequests: jest.fn(),
  getRetrievalRequest: jest.fn(),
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
  const getDiagnostic = jest.mocked(getAdminQuestionDiagnostic);
  getDiagnostic.mockResolvedValueOnce({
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
    evidence: { search_chunks: [], prompt_chunks: [] },
  });
  const client = new QueryClient();
  render(
    <QueryClientProvider client={client}>
      <AdminQuestionDiagnostics />
    </QueryClientProvider>,
  );

  expect(await screen.findByText('A saved question')).toBeInTheDocument();
  expect(getDiagnostic).not.toHaveBeenCalled();
  fireEvent.click(
    screen.getByRole('button', { name: 'questionDiagnostics.view' }),
  );
  expect(
    await screen.findByText('questionDiagnostics.search.failed'),
  ).toBeInTheDocument();
  expect(getDiagnostic).toHaveBeenCalledWith(
    'session',
    'question',
    expect.any(AbortSignal),
  );
  expect(
    screen.getAllByText('questionDiagnostics.noEvidenceChunks'),
  ).toHaveLength(2);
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

it('filters and displays an API retrieval with original chunks', async () => {
  jest.mocked(listQuestionDiagnostics).mockResolvedValue({
    total: 0,
    rows: [],
  });
  const listRequests = jest.mocked(listRetrievalRequests);
  const getRequest = jest.mocked(getRetrievalRequest);
  listRequests.mockResolvedValue({
    total: 1,
    rows: [
      {
        id: 'request-id-123',
        user_id: 'user-7',
        question: 'Where is the source?',
        dataset_ids: ['dataset-2'],
        chunk_count: 1,
      },
    ],
  });
  getRequest.mockResolvedValue({
    id: 'request-id-123',
    user_id: 'user-7',
    question: 'Where is the source?',
    dataset_ids: ['dataset-2'],
    chunk_count: 1,
    chunks: [
      {
        id: 'chunk-9',
        document_id: 'document-3',
        document_keyword: 'manual.pdf',
        dataset_id: 'dataset-2',
        content: 'The original chunk text.',
        similarity: 0.87,
      },
    ],
  });
  const client = new QueryClient();
  render(
    <QueryClientProvider client={client}>
      <AdminQuestionDiagnostics />
    </QueryClientProvider>,
  );

  fireEvent.mouseDown(
    screen.getByRole('tab', { name: 'questionDiagnostics.retrievalRequests' }),
    { button: 0 },
  );
  expect(await screen.findByText('request-id-123')).toBeInTheDocument();
  fireEvent.change(
    screen.getByRole('textbox', { name: 'questionDiagnostics.requestId' }),
    {
      target: { value: 'request-id-123' },
    },
  );
  fireEvent.click(screen.getByRole('button', { name: 'common.search' }));
  await waitFor(() =>
    expect(listRequests).toHaveBeenLastCalledWith(
      { page: 1, pageSize: 20, id: 'request-id-123' },
      expect.any(AbortSignal),
    ),
  );
  fireEvent.click(
    await screen.findByRole('button', {
      name: 'questionDiagnostics.viewChunks',
    }),
  );
  expect(
    await screen.findByText('The original chunk text.'),
  ).toBeInTheDocument();
  expect(screen.getByText(/manual\.pdf/)).toBeInTheDocument();
});
