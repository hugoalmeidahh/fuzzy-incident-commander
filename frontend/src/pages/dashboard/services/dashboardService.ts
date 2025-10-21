import { getIncidents } from "../../incident/services/incidentService";
import {
  MAX_INCIDENTS_FOR_STATS,
  DEFAULT_PAGE,
  DEFAULT_NA_VALUE,
  DEFAULT_AVERAGE_RESOLUTION_TIME,
  DEFAULT_SLA_PERCENTAGE,
  DEFAULT_PERCENTAGE_DECIMALS,
} from "../../../constants/incidents";

export interface DashboardStats {
  openIncidents: number;
  resolvedIncidents: number;
  totalIncidents: number;
  averageResolutionTime: string;
  slaPercentage: number;
}

export async function getDashboardStats(): Promise<DashboardStats> {
  try {
    const response = await getIncidents(
      {},
      DEFAULT_PAGE,
      MAX_INCIDENTS_FOR_STATS
    );
    const incidents = response.incidents || [];

    const openIncidents = incidents.filter(
      (incident) =>
        incident.status === "open" || incident.status === "in_progress"
    ).length;

    const resolvedIncidents = incidents.filter(
      (incident) => incident.status === "resolved"
    ).length;

    const totalIncidents = incidents.length;

    let averageResolutionTime = DEFAULT_NA_VALUE;
    if (resolvedIncidents > 0) {
      averageResolutionTime = DEFAULT_AVERAGE_RESOLUTION_TIME;
    }

    const slaPercentage =
      totalIncidents > 0
        ? ((resolvedIncidents / totalIncidents) * 100).toFixed(
            DEFAULT_PERCENTAGE_DECIMALS
          )
        : DEFAULT_SLA_PERCENTAGE.toString();

    return {
      openIncidents,
      resolvedIncidents,
      totalIncidents,
      averageResolutionTime,
      slaPercentage: parseFloat(slaPercentage),
    };
  } catch (error) {
    return {
      openIncidents: 0,
      resolvedIncidents: 0,
      totalIncidents: 0,
      averageResolutionTime: DEFAULT_NA_VALUE,
      slaPercentage: 0,
    };
  }
}

export const dashboardService = {
  getDashboardStats,
};
