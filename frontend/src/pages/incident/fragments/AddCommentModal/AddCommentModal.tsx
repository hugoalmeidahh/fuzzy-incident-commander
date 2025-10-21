import { useState, useEffect } from "react";
import { BdsButton, BdsTypo } from "blip-ds/dist/blip-ds-react";
import { Modal } from "../../../../components/Modal";
import { TEXTAREA_ROWS } from "../../../../constants/incidents";
import "./AddCommentModal.scss";

interface AddCommentModalProps {
  isOpen: boolean;
  onClose: () => void;
  onSubmit: (content: string) => Promise<void>;
  incidentTitle?: string;
  isLoading?: boolean;
}

export function AddCommentModal({
  isOpen,
  onClose,
  onSubmit,
  incidentTitle,
  isLoading = false,
}: AddCommentModalProps) {
  const [content, setContent] = useState("");
  const [error, setError] = useState("");

  useEffect(() => {
    if (isOpen) {
      setContent("");
      setError("");
    }
  }, [isOpen]);

  const handleSubmit = async () => {
    if (!content.trim()) {
      setError("O comentário não pode estar vazio");
      return;
    }

    if (content.trim().length < 3) {
      setError("O comentário deve ter no mínimo 3 caracteres");
      return;
    }

    await onSubmit(content.trim());
  };

  const handleClose = () => {
    setContent("");
    setError("");
    onClose();
  };

  return (
    <Modal
      isOpen={isOpen}
      onClose={handleClose}
      title="Adicionar Comentário"
      size="medium"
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
            {isLoading ? "Adicionando..." : "Adicionar Comentário"}
          </BdsButton>
        </>
      }
    >
      <div className="add-comment-modal">
        {incidentTitle && (
          <div className="add-comment-modal__header">
            <BdsTypo variant="fs-14" bold="bold" margin={false}>
              Incidente: {incidentTitle}
            </BdsTypo>
          </div>
        )}

        <div className="add-comment-modal__form">
          <div className="add-comment-modal__field">
            <BdsTypo
              variant="fs-14"
              bold="bold"
              className="add-comment-modal__label"
            >
              Comentário
            </BdsTypo>
            <textarea
              className="add-comment-modal__textarea"
              placeholder="Escreva seu comentário aqui..."
              value={content}
              onChange={(e) => {
                setContent(e.target.value);
                setError("");
              }}
              disabled={isLoading}
              rows={TEXTAREA_ROWS.MODAL}
            />
            {error && (
              <BdsTypo variant="fs-12" className="add-comment-modal__error">
                {error}
              </BdsTypo>
            )}
          </div>
        </div>
      </div>
    </Modal>
  );
}
