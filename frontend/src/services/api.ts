import axios from "axios";
import type {
  AxiosInstance,
  AxiosError,
  InternalAxiosRequestConfig,
} from "axios";

/**
 * Cliente HTTP base para comunicação com a API
 */
class ApiClient {
  private client: AxiosInstance;

  constructor() {
    this.client = axios.create({
      baseURL:
        import.meta.env.VITE_API_BASE_URL || "http://localhost:8080/api/v1",
      headers: {
        "Content-Type": "application/json",
      },
      timeout: 10000,
    });

    this.setupInterceptors();
  }

  /**
   * Configura interceptors para requests e responses
   */
  private setupInterceptors(): void {
    this.client.interceptors.request.use(
      (config: InternalAxiosRequestConfig) => {
        const token = this.getToken();
        if (token && config.headers) {
          config.headers.Authorization = `Bearer ${token}`;
        }
        return config;
      },
      (error: AxiosError) => {
        return Promise.reject(error);
      }
    );

    this.client.interceptors.response.use(
      (response) => response,
      (error: AxiosError) => {
        if (error.response?.status === 401) {
          this.clearToken();
          window.location.href = ROUTES.LOGIN;
        }
        return Promise.reject(this.handleError(error));
      }
    );
  }

  /**
   * Trata erros da API
   */
  private handleError(error: AxiosError): Error {
    if (error.response) {
      const data = error.response.data as any;
      return new Error(data.message || "Erro ao processar requisição");
    } else if (error.request) {
      return new Error("Erro de conexão. Verifique sua internet.");
    } else {
      return new Error("Erro desconhecido");
    }
  }

  /**
   * Obtém o token JWT do localStorage
   */
  private getToken(): string | null {
    return localStorage.getItem("token");
  }

  /**
   * Remove o token JWT do localStorage
   */
  private clearToken(): void {
    localStorage.removeItem("token");
    localStorage.removeItem("user");
  }

  /**
   * Salva o token JWT no localStorage
   */
  public setToken(token: string): void {
    localStorage.setItem("token", token);
  }

  /**
   * Limpa dados de autenticação
   */
  public clearAuth(): void {
    this.clearToken();
  }

  /**
   * Verifica se o usuário está autenticado
   */
  public isAuthenticated(): boolean {
    return !!this.getToken();
  }

  /**
   * GET request
   */
  public async get<T>(url: string, params?: any): Promise<T> {
    const response = await this.client.get<T>(url, { params });
    return response.data;
  }

  /**
   * POST request
   */
  public async post<T>(url: string, data?: any): Promise<T> {
    const response = await this.client.post<T>(url, data);
    return response.data;
  }

  /**
   * PATCH request
   */
  public async patch<T>(url: string, data?: any): Promise<T> {
    const response = await this.client.patch<T>(url, data);
    return response.data;
  }

  /**
   * PUT request
   */
  public async put<T>(url: string, data?: any): Promise<T> {
    const response = await this.client.put<T>(url, data);
    return response.data;
  }

  /**
   * DELETE request
   */
  public async delete<T>(url: string): Promise<T> {
    const response = await this.client.delete<T>(url);
    return response.data;
  }
}

export const apiClient = new ApiClient();

export type { AxiosError };
