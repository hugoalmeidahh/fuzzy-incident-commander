import type { ReactNode } from "react";
import {
  BdsModal,
  BdsModalAction,
  BdsModalCloseButton,
  BdsTypo,
} from "blip-ds/dist/blip-ds-react";
import "./Modal.scss";

interface ModalProps {
  isOpen: boolean;
  onClose: () => void;
  title?: string;
  children: ReactNode;
  actions?: ReactNode;
  showCloseButton?: boolean;
  size?: "small" | "medium" | "large";
}

export function Modal({
  isOpen,
  onClose,
  title,
  children,
  actions,
  showCloseButton = true,
  size = "medium",
}: ModalProps) {
  return (
    <BdsModal
      open={isOpen}
      onBdsModalChanged={(e) => {
        if (!e.detail) {
          onClose();
        }
      }}
      closeButton={false}
      outzoneClose={true}
      enterClose={false}
      size="dynamic"
    >
      {showCloseButton && <BdsModalCloseButton onClick={onClose} />}

      <div className={`modal modal--${size}`}>
        {title && (
          <div className="modal__title">
            <BdsTypo variant="fs-24" bold="bold">
              {title}
            </BdsTypo>
          </div>
        )}
        <div className="modal__content">{children}</div>
        {actions && <BdsModalAction>{actions}</BdsModalAction>}
      </div>
    </BdsModal>
  );
}
