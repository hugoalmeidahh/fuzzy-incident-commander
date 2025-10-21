/**
 * Classe base abstrata para todas as exceções customizadas
 *
 * @example
 * class MyCustomError extends BaseError {
 *   public statusCode = 400;
 *   public message: string;
 *
 *   constructor(message: string) {
 *     super(message);
 *     this.message = message;
 *   }
 * }
 */
export abstract class BaseError extends Error {
  abstract statusCode: number;
  abstract message: string;
  public code: string;
  public timestamp: Date;

  constructor(message: string) {
    super(message);
    this.name = this.constructor.name;
    this.code = this.getErrorCode();
    this.timestamp = new Date();

    Error.captureStackTrace(this, this.constructor);
  }

  /**
   * Retorna o código HTTP associado ao erro
   */
  public getStatusCode(): number {
    return this.statusCode;
  }

  /**
   * Retorna a mensagem formatada do erro
   */
  public getMessage(): string {
    return this.message.replace(/\n/g, " ").replace(/\s+/g, " ").trim();
  }

  /**
   * Retorna o código do erro em snake_case
   */
  private getErrorCode(): string {
    return this.name
      .replace(/([A-Z])/g, "_$1")
      .toLowerCase()
      .replace(/^_/, "");
  }

  /**
   * Serializa o erro para JSON
   */
  public toJSON(): Record<string, unknown> {
    return {
      name: this.name,
      code: this.code,
      message: this.getMessage(),
      statusCode: this.statusCode,
      timestamp: this.timestamp.toISOString(),
      stack: this.stack,
    };
  }
}
