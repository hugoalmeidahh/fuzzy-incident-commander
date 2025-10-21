import { memo } from "react";
import {
  BdsTableRow,
  BdsTableCell,
  BdsChip,
  BdsButtonIcon,
  BdsIcon,
  BdsTypo,
  BdsDivider,
} from "blip-ds/dist/blip-ds-react";
import type { Incident, IncidentComment } from "../../types/incident";
import { formatDateToBrazilian, getRelativeTime } from "../../../../helpers";
import {
  getStatusColor,
  getStatusLabel,
  getPriorityColor,
  getPriorityLabel,
} from "../../../../utils/incidentHelpers";
import { UI_LABELS } from "../../../../constants/incidents";
import "./ExpandableIncidentRow.scss";

interface ExpandableIncidentRowProps {
  incident: Incident;
  comments: IncidentComment[];
  isExpanded: boolean;
  onToggleExpand: () => void;
  onViewIncident: (id: string) => void;
  onEditIncident: (id: string) => void;
  onAddComment: (id: string) => void;
}

export const ExpandableIncidentRow = memo(function ExpandableIncidentRow({
  incident,
  comments,
  isExpanded,
  onToggleExpand,
  onViewIncident,
  onEditIncident,
  onAddComment,
}: ExpandableIncidentRowProps) {
  const safeComments = Array.isArray(comments) ? comments : [];

  return (
    <>
      <BdsTableRow>
        <BdsTableCell>
          <BdsTypo variant="fs-14" bold="bold">
            {incident.title}
          </BdsTypo>
        </BdsTableCell>
        <BdsTableCell>
          {/* @ts-expect-error - Props corretas do blip-ds, erro de tipagem */}
          <BdsChip color={getStatusColor(incident.status)} size="small">
            {getStatusLabel(incident.status)}
          </BdsChip>
        </BdsTableCell>
        <BdsTableCell>
          {/* @ts-expect-error - Props corretas do blip-ds, erro de tipagem */}
          <BdsChip color={getPriorityColor(incident.priority)} size="small">
            {getPriorityLabel(incident.priority)}
          </BdsChip>
        </BdsTableCell>
        <BdsTableCell>
          {formatDateToBrazilian(incident.created_at)}
        </BdsTableCell>
        <BdsTableCell>
          {incident.assigned_to || UI_LABELS.NOT_ASSIGNED}
        </BdsTableCell>
        <BdsTableCell>
          <div className="expandable-incident-row__actions">
            <BdsButtonIcon
              icon="eye-open"
              size="short"
              variant="tertiary"
              onClick={() => onViewIncident(incident.id)}
              title={UI_LABELS.VIEW_DETAILS}
            />
            <BdsButtonIcon
              icon="edit"
              size="short"
              variant="tertiary"
              onClick={() => onEditIncident(incident.id)}
              title={UI_LABELS.EDIT_INCIDENT}
            />
            <BdsButtonIcon
              icon="message-ballon"
              size="short"
              variant="tertiary"
              onClick={() => onAddComment(incident.id)}
              title={UI_LABELS.ADD_COMMENT}
            />
            <BdsButtonIcon
              icon={isExpanded ? "arrow-up" : "arrow-down"}
              size="short"
              variant="tertiary"
              onClick={onToggleExpand}
              title={
                isExpanded
                  ? UI_LABELS.COLLAPSE_COMMENTS
                  : UI_LABELS.EXPAND_COMMENTS
              }
            />
          </div>
        </BdsTableCell>
      </BdsTableRow>

      {isExpanded && (
        <BdsTableRow>
          <td colSpan={6} style={{ padding: 0 }}>
            <div className="expandable-incident-row__comments">
              <div className="expandable-incident-row__comments-header">
                <BdsTypo variant="fs-14" bold="bold">
                  {UI_LABELS.COMMENTS} ({safeComments.length})
                </BdsTypo>
              </div>

              {safeComments.length === 0 ? (
                <div className="expandable-incident-row__no-comments">
                  <BdsIcon
                    name="message-ballon"
                    size="medium"
                    color="ghost"
                  ></BdsIcon>
                  <BdsTypo variant="fs-14" color="ghost">
                    {UI_LABELS.NO_COMMENTS}
                  </BdsTypo>
                </div>
              ) : (
                <div className="expandable-incident-row__comments-list">
                  {safeComments.map((comment, index) => (
                    <div
                      key={comment.id}
                      className="expandable-incident-row__comment"
                    >
                      <div className="expandable-incident-row__comment-header">
                        <div className="expandable-incident-row__comment-author">
                          <BdsIcon name="avatar-user" size="small"></BdsIcon>
                          <div>
                            <BdsTypo variant="fs-14" bold="bold" margin={false}>
                              {comment.user_name ||
                                comment.author_name ||
                                "Usuário"}
                            </BdsTypo>
                            <BdsTypo
                              variant="fs-12"
                              color="ghost"
                              margin={false}
                            >
                              {formatDateToBrazilian(comment.created_at)} •{" "}
                              {getRelativeTime(comment.created_at)}
                            </BdsTypo>
                          </div>
                          <div className="expandable-incident-row__comment-body">
                            <BdsTypo variant="fs-14">{comment.content}</BdsTypo>
                          </div>
                        </div>
                      </div>
                      {index < safeComments.length - 1 && <BdsDivider />}
                    </div>
                  ))}
                </div>
              )}
            </div>
          </td>
        </BdsTableRow>
      )}
    </>
  );
});
