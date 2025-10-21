import { BaseError } from "./BaseError";

/**
 * Erro lançado quando um recurso não é encontrado
 *
 * @example
 * throw new NotFoundError('Incident', incidentId);
 */
export class NotFoundError extends BaseError {
  public statusCode = 404;
  public message: string;

  constructor(resource: string, identifier?: string | number) {
    const message = identifier
      ? `${resource} com ID '${identifier}' não encontrado`
      : `${resource} não encontrado`;

    super(message);
    this.message = message;
  }
}
