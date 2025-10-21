import { useState, useEffect } from "react";
import { BdsInput, BdsButton, BdsTypo } from "blip-ds/dist/blip-ds-react";
import { CustomSelect } from "../../../../components/CustomSelect";
import type {
  IncidentPriority,
  IncidentStatus,
  Incident,
} from "../../types/incident";
import type { BdsInputCustomEvent } from "blip-ds/dist/types/components";
import { Modal } from "../../../../components/Modal";
import {
  STATUS_OPTIONS,
  PRIORITY_OPTIONS,
} from "../../../../utils/incidentHelpers";
import {
  VALIDATION_MESSAGES,
  UI_LABELS,
  TEXTAREA_ROWS,
} from "../../../../constants/incidents";
import "./CreateIncidentModal.scss";

interface CreateIncidentModalProps {
  isOpen: boolean;
  onClose: () => void;
  onSubmit: (data: {
    title: string;
    description: string;
    priority: IncidentPriority;
    status?: IncidentStatus;
  }) => Promise<void>;
  incident?: Incident | null; // Para edição
  isLoading?: boolean;
}

export function CreateIncidentModal({
  isOpen,
  onClose,
  onSubmit,
  incident,
  isLoading = false,
}: CreateIncidentModalProps) {
  const [title, setTitle] = useState("");
  const [description, setDescription] = useState("");
  const [priority, setPriority] = useState<IncidentPriority>("medium");
  const [status, setStatus] = useState<IncidentStatus>("open");
  const [errors, setErrors] = useState({
    title: "",
    description: "",
    priority: "",
  });

  useEffect(() => {
    if (isOpen && incident) {
      setTitle(incident.title);
      setDescription(incident.description);
      setPriority(incident.priority);
      setStatus(incident.status);
    } else if (isOpen && !incident) {
      setTitle("");
      setDescription("");
      setPriority("medium");
      setStatus("open");
    }
  }, [isOpen, incident]);

  const handleSubmit = async () => {
    setErrors({ title: "", description: "", priority: "" });

    if (!title.trim()) {
      setErrors((prev) => ({
        ...prev,
        title: VALIDATION_MESSAGES.TITLE_REQUIRED,
      }));
      return;
    }

    if (!description.trim()) {
      setErrors((prev) => ({
        ...prev,
        description: VALIDATION_MESSAGES.DESCRIPTION_REQUIRED,
      }));
      return;
    }

    const payload = {
      title,
      description,
      priority,
      status: isEditMode ? status : undefined,
    };

    await onSubmit(payload);
  };

  const handleClose = () => {
    setTitle("");
    setDescription("");
    setPriority("medium");
    setErrors({ title: "", description: "", priority: "" });
    onClose();
  };

  const isEditMode = !!incident;

  return (
    <Modal
      isOpen={isOpen}
      onClose={handleClose}
      title={
        isEditMode
          ? UI_LABELS.EDIT_INCIDENT_TITLE
          : UI_LABELS.NEW_INCIDENT_TITLE
      }
      size="large"
      actions={
        <>
          <BdsButton
            variant="secondary"
            size="standard"
            onClick={handleClose}
            disabled={isLoading}
          >
            {UI_LABELS.CANCEL}
          </BdsButton>
          <BdsButton
            variant="primary"
            size="standard"
            onClick={handleSubmit}
            disabled={isLoading}
          >
            {isLoading
              ? isEditMode
                ? UI_LABELS.UPDATING
                : UI_LABELS.CREATING
              : isEditMode
              ? UI_LABELS.UPDATE
              : UI_LABELS.CREATE}
          </BdsButton>
        </>
      }
    >
      <div className="create-incident-modal">
        <div className="create-incident-modal__form">
          <div className="create-incident-modal__field">
            <BdsInput
              label={UI_LABELS.TITLE}
              placeholder={UI_LABELS.TITLE_PLACEHOLDER}
              value={title}
              onBdsInput={(e: BdsInputCustomEvent<KeyboardEvent>) =>
                setTitle((e.target as HTMLBdsInputElement).value || "")
              }
              danger={!!errors.title}
              errorMessage={errors.title}
              disabled={isLoading}
            />
          </div>

          {isEditMode && (
            <div className="create-incident-modal__field">
              <CustomSelect
                label={UI_LABELS.STATUS}
                value={status}
                options={STATUS_OPTIONS}
                onChange={(value) => setStatus(value as IncidentStatus)}
                disabled={isLoading}
              />
            </div>
          )}

          <div className="create-incident-modal__field">
            <CustomSelect
              label={UI_LABELS.PRIORITY}
              value={priority}
              options={PRIORITY_OPTIONS}
              onChange={(value) => setPriority(value as IncidentPriority)}
              disabled={isLoading}
            />
          </div>

          <div className="create-incident-modal__field">
            <BdsTypo
              variant="fs-14"
              bold="bold"
              className="create-incident-modal__label"
            >
              {UI_LABELS.DESCRIPTION}
            </BdsTypo>
            <textarea
              className="create-incident-modal__textarea"
              placeholder={UI_LABELS.DESCRIPTION_PLACEHOLDER}
              value={description}
              onChange={(e) => setDescription(e.target.value)}
              disabled={isLoading}
              rows={TEXTAREA_ROWS.DESCRIPTION}
            />
            {errors.description && (
              <BdsTypo variant="fs-12" className="create-incident-modal__error">
                {errors.description}
              </BdsTypo>
            )}
          </div>
        </div>
      </div>
    </Modal>
  );
}
