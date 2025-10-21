import { ValidationError } from "../../../errors";
import type { RegisterCredentials, RegisterResponse } from "../types/register";
import { apiClient } from "../../../services/api";

/**
 * Valida as credenciais de registro
 */
function validateCredentials(
  email: string,
  password: string,
  name: string
): void {
  if (!email || !email.trim()) {
    throw new ValidationError("Email é obrigatório");
  }

  if (!email.includes("@")) {
    throw new ValidationError("Email inválido");
  }

  if (!password || password.length < 8) {
    throw new ValidationError("Senha deve ter no mínimo 8 caracteres");
  }

  if (!name || name.trim().length < 3) {
    throw new ValidationError("Nome deve ter no mínimo 3 caracteres");
  }
}

/**
 * Registra um novo usuário
 */
export async function register(
  credentials: RegisterCredentials
): Promise<RegisterResponse> {
  validateCredentials(
    credentials.email,
    credentials.password,
    credentials.name
  );

  const data = await apiClient.post<RegisterResponse>(
    "/auth/register",
    credentials
  );
  apiClient.setToken(data.token);
  return data;
}
