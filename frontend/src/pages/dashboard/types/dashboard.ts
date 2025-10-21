/**
 * Types e interfaces para Dashboard
 */

export interface DashboardStats {
  open_incidents: number;
  resolved_incidents: number;
  average_resolution_time: string;
  current_sla: number;
}

export interface DashboardLoaderData {
  message: string;
}
