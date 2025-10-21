import { BaseError } from "./BaseError";

/**
 * Erro lançado quando o usuário não tem permissão para acessar um recurso
 *
 * @example
 * throw new ForbiddenError('Você não tem permissão para acessar este recurso');
 */
export class ForbiddenError extends BaseError {
  public statusCode = 403;
  public message: string;

  constructor(
    message: string = "Você não tem permissão para acessar este recurso"
  ) {
    super(message);
    this.message = message;
  }
}
