import { useCallback } from "react";
import { handleError } from "../utils/errorHandler";

/**
 * Hook personalizado para tratamento de erros
 * Usa as custom exceptions e o error handler centralizado
 *
 * @example
 * const handleError = useErrorHandler();
 *
 * try {
 *   await someAsyncOperation();
 * } catch (error) {
 *   handleError(error);
 * }
 */
export const useErrorHandler = () => {
  const handle = useCallback((error: unknown) => {
    handleError(error);
  }, []);

  return handle;
};
