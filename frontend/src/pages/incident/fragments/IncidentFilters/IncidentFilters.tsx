import { BdsButton } from "blip-ds/dist/blip-ds-react";
import { CustomSelect } from "../../../../components/CustomSelect";
import type { IncidentStatus, IncidentPriority } from "../../types/incident";
import {
  STATUS_OPTIONS_WITH_ALL,
  PRIORITY_OPTIONS_WITH_ALL,
} from "../../../../utils/incidentHelpers";
import { UI_LABELS } from "../../../../constants/incidents";
import "./IncidentFilters.scss";

interface IncidentFiltersProps {
  status?: IncidentStatus;
  priority?: IncidentPriority;
  onStatusChange: (status: IncidentStatus | undefined) => void;
  onPriorityChange: (priority: IncidentPriority | undefined) => void;
  onClearFilters: () => void;
}

export function IncidentFilters({
  status,
  priority,
  onStatusChange,
  onPriorityChange,
  onClearFilters,
}: IncidentFiltersProps) {
  const handleStatusChange = (value: string) => {
    onStatusChange(value === "all" ? undefined : (value as IncidentStatus));
  };

  const handlePriorityChange = (value: string) => {
    onPriorityChange(value === "all" ? undefined : (value as IncidentPriority));
  };

  return (
    <div className="incident-filters">
      <div className="incident-filters__field">
        <CustomSelect
          label={UI_LABELS.STATUS}
          value={status || "all"}
          options={STATUS_OPTIONS_WITH_ALL}
          onChange={handleStatusChange}
        />
      </div>

      <div className="incident-filters__field">
        <CustomSelect
          label={UI_LABELS.PRIORITY}
          value={priority || "all"}
          options={PRIORITY_OPTIONS_WITH_ALL}
          onChange={handlePriorityChange}
        />
      </div>

      <div className="incident-filters__actions">
        <BdsButton
          icon="close"
          variant="secondary"
          size="standard"
          onClick={onClearFilters}
        ></BdsButton>
      </div>
    </div>
  );
}
