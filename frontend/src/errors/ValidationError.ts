import { BaseError } from "./BaseError";

/**
 * Erro lançado quando há falha na validação de dados
 *
 * @example
 * throw new ValidationError('Email inválido');
 * throw new ValidationError('Email inválido', { field: 'email' });
 */
export class ValidationError extends BaseError {
  public statusCode = 400;
  public message: string;
  public field?: string;
  public details?: Record<string, unknown>;

  constructor(
    message: string,
    details?: { field?: string; [key: string]: unknown }
  ) {
    super(message);
    this.message = message;
    this.field = details?.field;
    this.details = details;
  }
}
