/**
 * Service de autenticação
 * Contém toda a lógica de negócio relacionada ao login
 */

import { ValidationError } from "../../../errors";
import type { LoginCredentials, LoginResponse } from "../types/login";
import { apiClient } from "../../../services/api";

/**
 * Valida credenciais antes de enviar para o servidor
 * Lança ValidationError se inválido
 */
export function validateCredentials(email: string, password: string): void {
  if (!email || email.trim().length === 0) {
    throw new ValidationError("Email é obrigatório", { field: "email" });
  }

  if (!email.includes("@")) {
    throw new ValidationError("Email inválido", { field: "email" });
  }

  if (!password || password.trim().length === 0) {
    throw new ValidationError("Senha é obrigatória", { field: "password" });
  }

  if (password.length < 6) {
    throw new ValidationError("Senha deve ter no mínimo 6 caracteres", {
      field: "password",
    });
  }
}

/**
 * Autentica usuário via API
 *
 * @throws {ValidationError} Se as credenciais forem inválidas
 * @throws {UnauthorizedError} Se o login falhar
 */
export async function authenticate(
  credentials: LoginCredentials
): Promise<LoginResponse> {
  validateCredentials(credentials.email, credentials.password);

  const data = await apiClient.post<LoginResponse>("/auth/login", credentials);

  apiClient.setToken(data.token);

  return data;
}

/**
 * Salva dados de autenticação no localStorage
 */
export function saveAuthData(token: string, user: LoginResponse["user"]): void {
  apiClient.setToken(token);
  localStorage.setItem("user_data", JSON.stringify(user));
}

/**
 * Remove dados de autenticação do localStorage
 */
export function removeAuthData(): void {
  apiClient.clearAuth();
  localStorage.removeItem("user_data");
}

/**
 * Verifica se usuário está autenticado
 */
export function isAuthenticated(): boolean {
  return apiClient.isAuthenticated();
}

/**
 * Obtém token do localStorage
 */
export function getAuthToken(): string | null {
  return localStorage.getItem("token");
}

/**
 * Obtém dados do usuário do localStorage
 */
export function getUserData(): LoginResponse["user"] | null {
  const userData = localStorage.getItem("user_data");
  return userData ? JSON.parse(userData) : null;
}
