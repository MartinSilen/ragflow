export interface QuestionDiagnostic {
  session_id: string;
  question_id: string;
  finding: string;
  scope: {
    dataset_ids: string[] | null;
    expected_document_ids: string[] | null;
    readable_expected_document_ids?: string[];
    state: string;
    empty_reason?: string;
  };
  search: string;
  search_document_count?: number;
  search_chunks: number;
  selected_chunks: number;
  selected_expected_chunks: number;
  answer: string;
}

export interface AdminQuestionDiagnostic {
  chat_id: string;
  session_id: string;
  question_id: string;
  user_id: string | null;
  question: string;
  diagnostic: QuestionDiagnostic;
}
