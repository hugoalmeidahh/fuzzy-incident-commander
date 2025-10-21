import { apiClient } from "./api";

export interface Account {
  id: number;
  name: string;
  created_at: string;
  updated_at: string;
}

export interface PaginatedAccountsResponse {
  accounts: Account[];
  total: number;
  page: number;
  per_page: number;
  total_pages: number;
}

/**
 * Busca todas as contas do usuário autenticado
 */
export async function getUserAccounts(
  page: number = 1,
  perPage: number = 10
): Promise<PaginatedAccountsResponse> {
  const params = new URLSearchParams();
  params.append("page", String(page));
  params.append("per_page", String(perPage));

  const response = await apiClient.get<PaginatedAccountsResponse>(
    `/accounts?${params.toString()}`
  );
  return response;
}

/**
 * Busca uma conta específica por ID
 */
export async function getAccountById(id: string): Promise<Account> {
  const account = await apiClient.get<Account>(`/accounts/${id}`);
  return account;
}

export const accountService = {
  getUserAccounts,
  getAccountById,
};
