import type {
  IncidentStatus,
  IncidentPriority,
} from "../pages/incident/types/incident";

export const getStatusColor = (status: IncidentStatus): string => {
  const colors: Record<IncidentStatus, string> = {
    open: "system",
    in_progress: "warning",
    resolved: "success",
    cancelled: "delete",
  };
  return colors[status];
};

export const getStatusLabel = (status: IncidentStatus): string => {
  const labels: Record<IncidentStatus, string> = {
    open: "Aberto",
    in_progress: "Em Andamento",
    resolved: "Resolvido",
    cancelled: "Cancelado",
  };
  return labels[status];
};

export const getPriorityColor = (priority: IncidentPriority): string => {
  const colors: Record<IncidentPriority, string> = {
    low: "default",
    medium: "warning",
    high: "system",
    critical: "delete",
  };
  return colors[priority];
};

export const getPriorityLabel = (priority: IncidentPriority): string => {
  const labels: Record<IncidentPriority, string> = {
    low: "Baixa",
    medium: "Média",
    high: "Alta",
    critical: "Crítica",
  };
  return labels[priority];
};

export const STATUS_OPTIONS = [
  { value: "open", label: "Aberto" },
  { value: "in_progress", label: "Em Andamento" },
  { value: "resolved", label: "Resolvido" },
  { value: "cancelled", label: "Cancelado" },
];

export const STATUS_OPTIONS_WITH_ALL = [
  { value: "all", label: "Todos" },
  ...STATUS_OPTIONS,
];

export const PRIORITY_OPTIONS = [
  { value: "low", label: "Baixa" },
  { value: "medium", label: "Média" },
  { value: "high", label: "Alta" },
  { value: "critical", label: "Crítica" },
];

export const PRIORITY_OPTIONS_WITH_ALL = [
  { value: "all", label: "Todas" },
  ...PRIORITY_OPTIONS,
];
