import { useState, useEffect } from "react";
import { BdsTypo, BdsLoadingSpinner } from "blip-ds/dist/blip-ds-react";
import { DashboardCard } from "../../components/DashboardCard";
import { getDashboardStats } from "./services/dashboardService";
import type { DashboardStats } from "./services/dashboardService";
import "./DashboardPage.scss";

export function DashboardPage() {
  const [stats, setStats] = useState<DashboardStats | null>(null);
  const [isLoading, setIsLoading] = useState(true);

  useEffect(() => {
    const loadStats = async () => {
      setIsLoading(true);
      try {
        const dashboardStats = await getDashboardStats();
        setStats(dashboardStats);
      } catch (error) {
      } finally {
        setIsLoading(false);
      }
    };

    loadStats();
  }, []);

  if (isLoading) {
    return (
      <div className="dashboard-page">
        <div className="dashboard-page__header">
          <div>
            <BdsTypo variant="fs-32" bold="bold">
              Dashboard
            </BdsTypo>
            <BdsTypo variant="fs-14" color="ghost">
              Visão geral dos incidentes
            </BdsTypo>
          </div>
        </div>
        <div className="dashboard-page__loading">
          <BdsLoadingSpinner size="large" />
          <BdsTypo variant="fs-16" color="ghost">
            Carregando estatísticas...
          </BdsTypo>
        </div>
      </div>
    );
  }

  return (
    <div className="dashboard-page">
      <div className="dashboard-page__header">
        <div>
          <BdsTypo variant="fs-32" bold="bold">
            Dashboard
          </BdsTypo>
          <BdsTypo variant="fs-14" color="ghost">
            Visão geral dos incidentes e métricas de performance
          </BdsTypo>
        </div>
      </div>

      <div className="dashboard-page__grid">
        <DashboardCard
          title="Incidents Abertos"
          value={stats?.openIncidents || 0}
          subtitle="Requerem atenção"
          icon="message-ballon"
          iconColor="system"
          variant="open"
        />

        <DashboardCard
          title="Incidents Resolvidos"
          value={stats?.resolvedIncidents || 0}
          subtitle="Concluídos com sucesso"
          icon="checkball"
          iconColor="success"
          variant="resolved"
        />

        <DashboardCard
          title="Tempo Médio de Resolução"
          value={stats?.averageResolutionTime || "N/A"}
          subtitle="Eficiência operacional"
          icon="clock"
          iconColor="warning"
          variant="time"
        />

        <DashboardCard
          title="SLA Atual"
          value={`${stats?.slaPercentage || 0}%`}
          subtitle="Conformidade com metas"
          icon="target"
          iconColor="primary"
          variant="sla"
        />
      </div>
    </div>
  );
}
