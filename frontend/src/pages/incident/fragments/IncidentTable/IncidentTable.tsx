import { useState } from "react";
import {
  BdsTable,
  BdsTableHeader,
  BdsTableBody,
  BdsTableTh,
} from "blip-ds/dist/blip-ds-react";
import type { Incident, IncidentComment } from "../../types/incident";
import { ExpandableIncidentRow } from "../ExpandableIncidentRow";
import { getIncidentComments } from "../../services/incidentService";
import { UI_LABELS } from "../../../../constants/incidents";
import "./IncidentTable.scss";

interface IncidentTableProps {
  incidents: Incident[];
  onViewIncident: (id: string) => void;
  onEditIncident: (id: string) => void;
  onAddComment: (id: string) => void;
}

export function IncidentTable({
  incidents,
  onViewIncident,
  onEditIncident,
  onAddComment,
}: IncidentTableProps) {
  const [expandedRows, setExpandedRows] = useState<Set<string>>(new Set());
  const [commentsCache, setCommentsCache] = useState<
    Record<string, IncidentComment[]>
  >({});

  const toggleRow = async (incidentId: string) => {
    const isExpanded = expandedRows.has(incidentId);
    const newExpandedRows = new Set(expandedRows);

    if (isExpanded) {
      newExpandedRows.delete(incidentId);
    } else {
      newExpandedRows.add(incidentId);
      if (!commentsCache[incidentId]) {
        try {
          const comments = await getIncidentComments(incidentId);
          setCommentsCache((prev) => ({ ...prev, [incidentId]: comments }));
        } catch {
          setCommentsCache((prev) => ({ ...prev, [incidentId]: [] }));
        }
      }
    }

    setExpandedRows(newExpandedRows);
  };

  if (!incidents || incidents.length === 0) {
    return (
      <div className="incident-table__empty">
        <p>Nenhum incidente encontrado.</p>
      </div>
    );
  }

  return (
    <div className="incident-table">
      <BdsTable>
        <BdsTableHeader>
          <tr>
            <BdsTableTh>{UI_LABELS.TITLE}</BdsTableTh>
            <BdsTableTh>{UI_LABELS.STATUS}</BdsTableTh>
            <BdsTableTh>{UI_LABELS.PRIORITY}</BdsTableTh>
            <BdsTableTh>{UI_LABELS.CREATION_DATE}</BdsTableTh>
            <BdsTableTh>{UI_LABELS.ASSIGNED_TO}</BdsTableTh>
            <BdsTableTh>Ações</BdsTableTh>
          </tr>
        </BdsTableHeader>
        <BdsTableBody>
          {incidents.map((incident) => (
            <ExpandableIncidentRow
              key={incident.id}
              incident={incident}
              comments={commentsCache[incident.id] || []}
              isExpanded={expandedRows.has(incident.id)}
              onToggleExpand={() => toggleRow(incident.id)}
              onViewIncident={onViewIncident}
              onEditIncident={onEditIncident}
              onAddComment={onAddComment}
            />
          ))}
        </BdsTableBody>
      </BdsTable>
    </div>
  );
}
