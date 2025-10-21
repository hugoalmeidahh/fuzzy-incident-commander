import { BaseError } from "./BaseError";

/**
 * Erro lançado quando há falha na comunicação com a API
 *
 * @example
 * throw new ApiError('Falha ao conectar com o servidor', 500);
 */
export class ApiError extends BaseError {
  public statusCode: number;
  public message: string;
  public originalError?: Error;

  constructor(
    message: string,
    statusCode: number = 500,
    originalError?: Error
  ) {
    super(message);
    this.message = message;
    this.statusCode = statusCode;
    this.originalError = originalError;
  }

  /**
   * Cria um ApiError a partir de uma resposta HTTP
   */
  static fromResponse(response: Response, body?: unknown): ApiError {
    const statusCode = response.status;
    const message =
      (body as { message?: string })?.message || response.statusText;

    return new ApiError(message, statusCode);
  }
}
