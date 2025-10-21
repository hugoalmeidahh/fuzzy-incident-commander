import { memo } from "react";
import {
  BdsCard,
  BdsCardBody,
  BdsTypo,
  BdsIcon,
} from "blip-ds/dist/blip-ds-react";
import "./DashboardCard.scss";

interface DashboardCardProps {
  title: string;
  value: string | number;
  subtitle: string;
  icon: string;
  iconColor: "primary" | "success" | "warning" | "system" | "ghost";
  variant?: "default" | "open" | "resolved" | "time" | "sla";
}

export const DashboardCard = memo(function DashboardCard({
  title,
  value,
  subtitle,
  icon,
  iconColor,
  variant = "default",
}: DashboardCardProps) {
  return (
    <BdsCard className={`dashboard-card dashboard-card--${variant}`}>
      <BdsCardBody>
        <div className="dashboard-card__icon">
          <BdsIcon name={icon} size="large" color={iconColor} />
        </div>
        <div className="dashboard-card__content">
          <BdsTypo variant="fs-14" className="dashboard-card__title">
            {title}
          </BdsTypo>
          <BdsTypo
            variant="fs-40"
            bold="bold"
            className="dashboard-card__value"
          >
            {value}
          </BdsTypo>
          <BdsTypo
            variant="fs-12"
            color="ghost"
            className="dashboard-card__subtitle"
          >
            {subtitle}
          </BdsTypo>
        </div>
      </BdsCardBody>
    </BdsCard>
  );
});
