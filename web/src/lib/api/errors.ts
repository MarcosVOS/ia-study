// The single error handler of the web (ADR-0013): the message comes from `code`, the
// field messages from `errors`. A missing code fails the type check.
import type { ErrorCode, FieldErrorCode, Problem } from './client';

export const errorMessages: Record<ErrorCode, string> = {
	unauthenticated: 'Sua sessão expirou. Entre de novo.',
	invalid_credentials: 'E-mail ou senha incorretos.',
	not_found: 'Não encontramos o que você procurou.',
	password_reset_invalid: 'Este link de redefinição de senha é inválido ou expirou. Peça um novo.',
	email_taken: 'Já existe uma conta com este e-mail.',
	subject_name_taken: 'Você já tem uma disciplina com este nome.',
	document_name_taken: 'Já existe um PDF com este nome nesta disciplina.',
	quiz_in_progress: 'Já existe uma sessão em andamento nesta disciplina.',
	quiz_preparation_running: 'Uma sessão está sendo preparada nesta disciplina. Aguarde.',
	no_questions_to_retry: 'Não há questões erradas para refazer.',
	quiz_not_in_progress: 'Esta sessão não está mais em andamento.',
	answer_exists: 'Esta questão já foi respondida.',
	question_out_of_order: 'Esta não é a questão atual da sessão.',
	report_exists: 'Esta questão já foi reportada.',
	file_too_large: 'O PDF passa do tamanho máximo permitido.',
	not_a_pdf: 'O arquivo enviado não é um PDF.',
	validation_failed: 'Confira os campos destacados.',
	too_many_attempts: 'Muitas tentativas. Tente de novo em alguns minutos.',
	invalid_cursor: 'Não foi possível carregar mais itens. Recarregue a página.',
	malformed_request: 'Não foi possível enviar os dados. Recarregue a página e tente de novo.',
	internal_error: 'Algo deu errado. Tente de novo em instantes.',
	cross_origin_request: 'Não foi possível enviar. Recarregue a página e tente de novo.'
};

export const fieldMessages: Record<FieldErrorCode, string> = {
	required: 'Preencha este campo.',
	too_long: 'Texto longo demais.',
	invalid_format: 'Formato inválido.',
	invalid_password: 'A senha não atende aos requisitos.',
	invalid_option: 'Escolha uma das opções.',
	too_short: 'Texto curto demais.'
};

export interface UserError {
	message: string;
	fields: Record<string, string>;
}

function isProblem(e: unknown): e is Problem {
	return (
		typeof e === 'object' &&
		e !== null &&
		typeof (e as Problem).status === 'number' &&
		typeof (e as Problem).code === 'string' &&
		(e as Problem).code in errorMessages
	);
}

/** Turns an API error, a non-Problem body or a network failure into screen messages. */
export function toUserError(error: unknown): UserError {
	if (!isProblem(error)) return { message: errorMessages.internal_error, fields: {} };
	const fields: Record<string, string> = {};
	for (const f of error.errors ?? []) fields[f.field] = fieldMessages[f.code];
	return { message: errorMessages[error.code], fields };
}
