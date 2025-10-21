import {
  ApiError,
  NotFoundError,
  UnauthorizedError,
  ForbiddenError,
  ValidationError,
} from "../errors";
import { ROUTES } from "../constants/routes";

export const handleError = (error: unknown): void => {
  console.error("Erro capturado:", error);

  if (error instanceof ApiError) {
    handleApiError(error);
    return;
  }

  if (error instanceof NotFoundError) {
    handleNotFoundError(error);
    return;
  }

  if (error instanceof UnauthorizedError) {
    handleUnauthorizedError(error);
    return;
  }

  if (error instanceof ForbiddenError) {
    handleForbiddenError(error);
    return;
  }

  if (error instanceof ValidationError) {
    handleValidationError(error);
    return;
  }

  handleGenericError(error);
};

const handleApiError = (error: ApiError): void => {
  const message = error.getMessage();

  console.error("API Error:", message);
};

const handleNotFoundError = (error: NotFoundError): void => {
  const message = error.getMessage();

  console.error("Not Found:", message);
};

const handleUnauthorizedError = (error: UnauthorizedError): void => {
  const message = error.getMessage();

  window.location.href = ROUTES.LOGIN;

  console.error("Unauthorized:", message);
};

const handleForbiddenError = (error: ForbiddenError): void => {
  const message = error.getMessage();

  console.error("Forbidden:", message);
};

const handleValidationError = (error: ValidationError): void => {
  const message = error.getMessage();

  console.error("Validation Error:", message);
};

const handleGenericError = (error: unknown): void => {
  const message = error instanceof Error ? error.message : "Erro desconhecido";

  console.error("Generic Error:", message);
};

export const withErrorHandling = <T extends (...args: any[]) => Promise<any>>(
  fn: T
): T => {
  return (async (...args: Parameters<T>) => {
    try {
      return await fn(...args);
    } catch (error) {
      handleError(error);
      throw error;
    }
  }) as T;
};
