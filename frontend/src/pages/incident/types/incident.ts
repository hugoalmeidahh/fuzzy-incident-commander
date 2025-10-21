/**
 * Types e interfaces para Incidentes
 */

export type IncidentStatus = "open" | "in_progress" | "resolved" | "cancelled";

export type IncidentPriority = "low" | "medium" | "high" | "critical";

export interface Incident {
  id: string;
  title: string;
  description: string;
  status: IncidentStatus;
  priority: IncidentPriority;
  created_at: string;
  updated_at: string;
  created_by: string;
  created_by_name?: string;
  assigned_to?: string;
  assigned_to_name?: string;
  is_read?: boolean;
}

export interface IncidentComment {
  id: string;
  incident_id: string;
  content: string;
  created_at: string;
  created_by?: string;
  user_name?: string;
  user_email?: string;
  author_name?: string; // Fallback
}

export interface IncidentFilters {
  status?: IncidentStatus;
  priority?: IncidentPriority;
  start_date?: string;
  end_date?: string;
}

export interface IncidentListResponse {
  incidents: Incident[];
  total: number;
  page: number;
  per_page: number;
  total_pages: number;
}

export interface CreateIncidentRequest {
  title: string;
  description: string;
  priority: IncidentPriority;
}

export interface UpdateIncidentStatusRequest {
  status: IncidentStatus;
}

export interface CreateCommentRequest {
  content: string;
}
