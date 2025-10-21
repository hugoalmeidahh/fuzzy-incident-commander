import { useState, useEffect } from "react";
import { BdsButton, BdsTypo } from "blip-ds/dist/blip-ds-react";
import { CustomSelect } from "../../../../components/CustomSelect";
import type { IncidentStatus } from "../../types/incident";
import { Modal } from "../../../../components/Modal";
import "./UpdateStatusModal.scss";

interface UpdateStatusModalProps {
  isOpen: boolean;
  onClose: () => void;
  onSubmit: (status: IncidentStatus) => Promise<void>;
  currentStatus?: IncidentStatus;
  incidentTitle?: string;
  incidentDescription?: string;
  isLoading?: boolean;
}

export function UpdateStatusModal({
  isOpen,
  onClose,
  onSubmit,
  currentStatus = "open",
  incidentTitle,
  incidentDescription,
  isLoading = false,
}: UpdateStatusModalProps) {
  const [status, setStatus] = useState<IncidentStatus>(currentStatus);
  const [error, setError] = useState("");

  useEffect(() => {
    if (isOpen) {
      setStatus(currentStatus);
      setError("");
    }
  }, [isOpen, currentStatus]);

  const handleSubmit = async () => {
    if (!status) {
      setError("Selecione um status");
      return;
    }

    if (status === currentStatus) {
      setError("Selecione um status diferente do atual");
      return;
    }

    await onSubmit(status);
  };

  const handleClose = () => {
    setStatus(currentStatus);
    setError("");
    onClose();
  };

  const getStatusLabel = (status: IncidentStatus): string => {
    const labels: Record<IncidentStatus, string> = {
      open: "Aberto",
      in_progress: "Em Andamento",
      resolved: "Resolvido",
      cancelled: "Cancelado",
    };
    return labels[status];
  };

  const statusOptions = [
    { value: "open", label: "Aberto" },
    { value: "in_progress", label: "Em Andamento" },
    { value: "resolved", label: "Resolvido" },
    { value: "cancelled", label: "Cancelado" },
  ];

  return (
    <Modal
      isOpen={isOpen}
      onClose={handleClose}
      title="Atualizar Status do Incidente"
      size="large"
      actions={
        <>
          <BdsButton
            variant="secondary"
            size="standard"
            onClick={handleClose}
            disabled={isLoading}
          >
            Cancelar
          </BdsButton>
          <BdsButton
            variant="primary"
            size="standard"
            onClick={handleSubmit}
            disabled={isLoading}
          >
            {isLoading ? "Atualizando..." : "Atualizar Status"}
          </BdsButton>
        </>
      }
    >
      <div className="update-status-modal">
        {incidentTitle && (
          <div className="update-status-modal__header">
            <BdsTypo variant="fs-16" bold="bold" margin={false}>
              {incidentTitle}
            </BdsTypo>
            {incidentDescription && (
              <BdsTypo variant="fs-14" color="ghost" margin={false}>
                {incidentDescription}
              </BdsTypo>
            )}
            <div className="update-status-modal__current-status">
              <BdsTypo variant="fs-14" margin={false}>
                <strong>Status Atual:</strong> {getStatusLabel(currentStatus)}
              </BdsTypo>
            </div>
          </div>
        )}

        <div className="update-status-modal__form">
          <div className="update-status-modal__field">
            <CustomSelect
              label="Novo Status"
              value={status}
              options={statusOptions}
              onChange={(value) => {
                setStatus(value as IncidentStatus);
                setError(""); // Limpar erro ao mudar seleção
              }}
              error={!!error}
              errorMessage={error}
              disabled={isLoading}
            />
          </div>
        </div>
      </div>
    </Modal>
  );
}
