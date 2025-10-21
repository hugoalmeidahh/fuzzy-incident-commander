import { memo } from "react";
import { BdsButton, BdsTypo, BdsIcon } from "blip-ds/dist/blip-ds-react";
import type { Incident } from "../../types/incident";
import { formatDateToBrazilian, getRelativeTime } from "../../../../helpers";
import {
  getStatusLabel,
  getPriorityLabel,
} from "../../../../utils/incidentHelpers";
import { UI_LABELS } from "../../../../constants/incidents";
import "./IncidentInfo.scss";

interface IncidentInfoProps {
  incident: Incident;
  onUpdateStatus: () => void;
}

export const IncidentInfo = memo(function IncidentInfo({
  incident,
  onUpdateStatus,
}: IncidentInfoProps) {
  if (!incident) {
    return null;
  }

  return (
    <div className="incident-info">
      <div className="incident-info__header">
        <div className="incident-info__title-section">
          <BdsTypo variant="fs-20" bold="bold">
            {incident.title}
          </BdsTypo>
        </div>
        <div className="incident-info__actions">
          <BdsButton variant="primary" size="standard" onClick={onUpdateStatus}>
            {UI_LABELS.UPDATE_STATUS}
          </BdsButton>
        </div>
      </div>

      <div className="incident-info__main">
        <div className="incident-info__description">
          <BdsTypo variant="fs-14" bold="bold" margin={false}>
            {UI_LABELS.DESCRIPTION}
          </BdsTypo>
          <BdsTypo variant="fs-14" margin={false}>
            {incident.description}
          </BdsTypo>
        </div>

        <div className="incident-info__sidebar">
          <div className="incident-info__detail-item">
            <BdsIcon name="status" size="small" color="ghost"></BdsIcon>
            <div>
              <BdsTypo variant="fs-12" bold="bold" margin={false}>
                {UI_LABELS.STATUS}
              </BdsTypo>
              <BdsTypo variant="fs-14" margin={false}>
                {getStatusLabel(incident.status)}
              </BdsTypo>
            </div>
          </div>

          <div className="incident-info__detail-item">
            <BdsIcon name="priorization" size="small" color="ghost"></BdsIcon>
            <div>
              <BdsTypo variant="fs-12" bold="bold" margin={false}>
                {UI_LABELS.PRIORITY}
              </BdsTypo>
              <BdsTypo variant="fs-14" margin={false}>
                {getPriorityLabel(incident.priority)}
              </BdsTypo>
            </div>
          </div>

          <div className="incident-info__detail-item">
            <BdsIcon name="calendar" size="small" color="ghost"></BdsIcon>
            <div>
              <BdsTypo variant="fs-12" bold="bold" margin={false}>
                {UI_LABELS.CREATION_DATE}
              </BdsTypo>
              <BdsTypo variant="fs-14" margin={false}>
                {formatDateToBrazilian(incident.created_at)}
              </BdsTypo>
              <BdsTypo variant="fs-12" color="ghost" margin={false}>
                {getRelativeTime(incident.created_at)}
              </BdsTypo>
            </div>
          </div>

          <div className="incident-info__detail-item">
            <BdsIcon name="refresh" size="small" color="ghost"></BdsIcon>
            <div>
              <BdsTypo variant="fs-12" bold="bold" margin={false}>
                {UI_LABELS.LAST_UPDATE}
              </BdsTypo>
              <BdsTypo variant="fs-14" margin={false}>
                {formatDateToBrazilian(incident.updated_at)}
              </BdsTypo>
              <BdsTypo variant="fs-12" color="ghost" margin={false}>
                {getRelativeTime(incident.updated_at)}
              </BdsTypo>
            </div>
          </div>

          <div className="incident-info__detail-item">
            <BdsIcon name="avatar-user" size="small" color="ghost"></BdsIcon>
            <div>
              <BdsTypo variant="fs-12" bold="bold" margin={false}>
                {UI_LABELS.CREATED_BY}
              </BdsTypo>
              <BdsTypo variant="fs-14" margin={false}>
                {incident.created_by_name || incident.created_by}
              </BdsTypo>
            </div>
          </div>

          {incident.assigned_to && (
            <div className="incident-info__detail-item">
              <BdsIcon name="user-active" size="small" color="ghost"></BdsIcon>
              <div>
                <BdsTypo variant="fs-12" bold="bold" margin={false}>
                  {UI_LABELS.ASSIGNED_TO}
                </BdsTypo>
                <BdsTypo variant="fs-14" margin={false}>
                  {incident.assigned_to_name || incident.assigned_to}
                </BdsTypo>
              </div>
            </div>
          )}
        </div>
      </div>
    </div>
  );
});
