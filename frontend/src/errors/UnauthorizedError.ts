import { BaseError } from "./BaseError";

/**
 * Erro lançado quando o usuário não está autenticado
 *
 * @example
 * throw new UnauthorizedError('Você precisa fazer login para acessar este recurso');
 */
export class UnauthorizedError extends BaseError {
  public statusCode = 401;
  public message: string;

  constructor(
    message: string = "Você precisa fazer login para acessar este recurso"
  ) {
    super(message);
    this.message = message;
  }
}
