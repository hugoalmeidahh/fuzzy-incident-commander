import type {
  Incident,
  IncidentFilters,
  IncidentListResponse,
  CreateIncidentRequest,
  UpdateIncidentStatusRequest,
  CreateCommentRequest,
  IncidentComment,
} from "../types/incident";
import { apiClient } from "../../../services/api";

/**
 * Busca lista de incidentes com filtros e paginação
 */
export async function getIncidents(
  filters: IncidentFilters = {},
  page: number = 1,
  perPage: number = 10
): Promise<IncidentListResponse> {
  const params: Record<string, any> = {
    page,
    per_page: perPage,
  };
  if (filters.status) params.status = filters.status;
  if (filters.priority) params.priority = filters.priority;

  const data = await apiClient.get<IncidentListResponse>("/incidents", params);

  if (!data.incidents) {
    data.incidents = [];
  }

  return data;
}

/**
 * Busca um incidente específico por ID
 */
export async function getIncidentById(id: string): Promise<Incident | null> {
  const data = await apiClient.get<Incident>(`/incidents/${id}`);
  return data || null;
}

/**
 * Cria um novo incidente
 */
export async function createIncident(
  data: CreateIncidentRequest
): Promise<Incident> {
  const created = await apiClient.post<Incident>("/incidents", data);
  return created;
}

/**
 * Atualiza um incidente (título, descrição, prioridade, status)
 */
export async function updateIncident(
  id: string,
  data: {
    title?: string;
    description?: string;
    priority?: string;
    status?: string;
  }
): Promise<Incident | null> {
  const updated = await apiClient.patch<Incident>(`/incidents/${id}`, data);
  return updated || null;
}

/**
 * Atualiza o status de um incidente
 */
export async function updateIncidentStatus(
  id: string,
  data: UpdateIncidentStatusRequest
): Promise<Incident | null> {
  const updated = await apiClient.patch<Incident>(`/incidents/${id}`, {
    status: data.status,
  });
  return updated || null;
}

/**
 * Busca comentários de um incidente
 */
export async function getIncidentComments(
  incidentId: string
): Promise<IncidentComment[]> {
  const data = await apiClient.get<any>(`/incidents/${incidentId}/comments`);
  return data.comments || [];
}

/**
 * Adiciona um comentário a um incidente
 */
export async function addIncidentComment(
  incidentId: string,
  data: CreateCommentRequest
): Promise<IncidentComment> {
  const created = await apiClient.post<IncidentComment>(
    `/incidents/${incidentId}/comments`,
    data
  );
  return created;
}

/**
 * Objeto que agrupa todos os serviços de incidentes
 */
export const incidentService = {
  getIncidents,
  getIncidentById,
  createIncident,
  updateIncident,
  updateIncidentStatus,
  getIncidentComments,
  addIncidentComment,
};
