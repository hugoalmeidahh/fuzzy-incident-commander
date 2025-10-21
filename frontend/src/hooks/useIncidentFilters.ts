import { useState, useCallback } from "react";
import type {
  IncidentStatus,
  IncidentPriority,
} from "../pages/incident/types/incident";

export interface IncidentFilters {
  status?: IncidentStatus;
  priority?: IncidentPriority;
}

interface UseIncidentFiltersReturn {
  filters: IncidentFilters;
  setStatus: (status: IncidentStatus | undefined) => void;
  setPriority: (priority: IncidentPriority | undefined) => void;
  clearFilters: () => void;
}

export function useIncidentFilters(
  initialFilters: IncidentFilters = {}
): UseIncidentFiltersReturn {
  const [filters, setFilters] = useState<IncidentFilters>(initialFilters);

  const setStatus = useCallback((status: IncidentStatus | undefined) => {
    setFilters((prev) => ({ ...prev, status }));
  }, []);

  const setPriority = useCallback((priority: IncidentPriority | undefined) => {
    setFilters((prev) => ({ ...prev, priority }));
  }, []);

  const clearFilters = useCallback(() => {
    setFilters({});
  }, []);

  return {
    filters,
    setStatus,
    setPriority,
    clearFilters,
  };
}
