import { useState, useEffect, useRef } from "react";
import {
  BdsButtonIcon,
  BdsIcon,
  BdsTypo,
  BdsButton,
} from "blip-ds/dist/blip-ds-react";
import type { Incident } from "../../pages/incident/types/incident";
import { Modal } from "../Modal";
import "./Notifications.scss";

interface Notification {
  id: string;
  incident: Incident;
  isRead: boolean;
  createdAt: string;
}

interface NotificationsProps {
  incidents: Incident[];
}

export function Notifications({ incidents }: NotificationsProps) {
  const [notifications, setNotifications] = useState<Notification[]>([]);
  const [isMenuOpen, setIsMenuOpen] = useState(false);
  const [selectedIncident, setSelectedIncident] = useState<Incident | null>(
    null
  );
  const [isModalOpen, setIsModalOpen] = useState(false);
  const menuRef = useRef<HTMLDivElement>(null);
  const buttonRef = useRef<HTMLBdsButtonIconElement>(null);

  useEffect(() => {
    if (!Array.isArray(incidents)) {
      setNotifications([]);
      return;
    }

    const newNotifications: Notification[] = incidents
      .filter((incident) => !incident.is_read)
      .map((incident) => ({
        id: `notification-${incident.id}`,
        incident,
        isRead: false,
        createdAt: incident.created_at,
      }));

    setNotifications(newNotifications);
  }, [incidents]);

  useEffect(() => {
    const handleClickOutside = (event: MouseEvent) => {
      if (
        menuRef.current &&
        !menuRef.current.contains(event.target as Node) &&
        buttonRef.current &&
        !buttonRef.current.contains(event.target as Node)
      ) {
        setIsMenuOpen(false);
      }
    };

    if (isMenuOpen) {
      document.addEventListener("mousedown", handleClickOutside);
    }

    return () => {
      document.removeEventListener("mousedown", handleClickOutside);
    };
  }, [isMenuOpen]);

  const unreadCount = notifications.filter((n) => !n.isRead).length;

  const handleViewIncident = (incident: Incident) => {
    setSelectedIncident(incident);
    setIsModalOpen(true);
    setIsMenuOpen(false);

    setNotifications((prev) =>
      prev.map((n) =>
        n.incident.id === incident.id ? { ...n, isRead: true } : n
      )
    );
  };

  const handleMarkAsRead = (notificationId: string) => {
    setNotifications((prev) =>
      prev.map((n) => (n.id === notificationId ? { ...n, isRead: true } : n))
    );
  };

  const handleMarkAllAsRead = () => {
    setNotifications((prev) => prev.map((n) => ({ ...n, isRead: true })));
  };

  const formatDate = (dateString: string): string => {
    const date = new Date(dateString);
    const now = new Date();
    const diffInSeconds = Math.floor((now.getTime() - date.getTime()) / 1000);

    if (diffInSeconds < 60) return "Agora";
    if (diffInSeconds < 3600)
      return `${Math.floor(diffInSeconds / 60)}min atrás`;
    if (diffInSeconds < 86400)
      return `${Math.floor(diffInSeconds / 3600)}h atrás`;
    return `${Math.floor(diffInSeconds / 86400)}d atrás`;
  };

  const getPriorityColor = (priority: string): string => {
    const colors: Record<string, string> = {
      low: "#4CAF50",
      medium: "#FF9800",
      high: "#F44336",
      critical: "#9C27B0",
    };
    return colors[priority] || colors.medium;
  };

  const getPriorityLabel = (priority: string): string => {
    const labels: Record<string, string> = {
      low: "Baixa",
      medium: "Média",
      high: "Alta",
      critical: "Crítica",
    };
    return labels[priority] || priority;
  };

  const getStatusLabel = (status: string): string => {
    const labels: Record<string, string> = {
      open: "Aberto",
      in_progress: "Em Andamento",
      resolved: "Resolvido",
      cancelled: "Cancelado",
    };
    return labels[status] || status;
  };

  return (
    <>
      <div className="notifications">
        <BdsButtonIcon
          ref={buttonRef}
          size="medium"
          variant="secondary"
          onClick={() => setIsMenuOpen(!isMenuOpen)}
          data-test="notifications-button"
        >
          <BdsIcon name="bell" size="medium"></BdsIcon>
          {unreadCount > 0 && (
            <span className="notifications__badge">{unreadCount}</span>
          )}
        </BdsButtonIcon>

        {isMenuOpen && (
          <div className="notifications__menu" ref={menuRef}>
            <div className="notifications__header">
              <BdsTypo variant="fs-16" bold="bold">
                Notificações
              </BdsTypo>
              {unreadCount > 0 && (
                <BdsButton
                  variant="ghost"
                  size="short"
                  onClick={handleMarkAllAsRead}
                >
                  Marcar todas como lidas
                </BdsButton>
              )}
            </div>

            <div className="notifications__list">
              {notifications.length === 0 ? (
                <div className="notifications__empty">
                  <BdsTypo variant="fs-14">Nenhuma notificação</BdsTypo>
                </div>
              ) : (
                notifications.map((notification) => (
                  <div
                    key={notification.id}
                    className={`notifications__item ${
                      !notification.isRead ? "notifications__item--unread" : ""
                    }`}
                  >
                    <div className="notifications__item-content">
                      <div className="notifications__item-header">
                        <BdsTypo variant="fs-14" bold="bold">
                          {notification.incident.title}
                        </BdsTypo>
                        <span
                          className="notifications__priority"
                          style={{
                            color: getPriorityColor(
                              notification.incident.priority
                            ),
                          }}
                        >
                          {getPriorityLabel(notification.incident.priority)}
                        </span>
                      </div>
                      <BdsTypo variant="fs-12">
                        Status: {getStatusLabel(notification.incident.status)}
                      </BdsTypo>
                      <BdsTypo variant="fs-10">
                        {formatDate(notification.createdAt)}
                      </BdsTypo>
                    </div>
                    <div className="notifications__item-actions">
                      <BdsButton
                        variant="ghost"
                        size="short"
                        onClick={() =>
                          handleViewIncident(notification.incident)
                        }
                      >
                        Ver
                      </BdsButton>
                      {!notification.isRead && (
                        <BdsButton
                          variant="ghost"
                          size="short"
                          onClick={() => handleMarkAsRead(notification.id)}
                        >
                          Marcar como lida
                        </BdsButton>
                      )}
                    </div>
                  </div>
                ))
              )}
            </div>
          </div>
        )}
      </div>

      {selectedIncident && (
        <Modal
          isOpen={isModalOpen}
          onClose={() => setIsModalOpen(false)}
          title="Detalhes do Incidente"
          size="large"
        >
          <div className="incident-details">
            <div className="incident-details__row">
              <BdsTypo variant="fs-14" bold="bold">
                Título:
              </BdsTypo>
              <BdsTypo variant="fs-14">{selectedIncident.title}</BdsTypo>
            </div>

            <div className="incident-details__row">
              <BdsTypo variant="fs-14" bold="bold">
                Descrição:
              </BdsTypo>
              <BdsTypo variant="fs-14">{selectedIncident.description}</BdsTypo>
            </div>

            <div className="incident-details__row">
              <BdsTypo variant="fs-14" bold="bold">
                Status:
              </BdsTypo>
              <BdsTypo variant="fs-14">
                {getStatusLabel(selectedIncident.status)}
              </BdsTypo>
            </div>

            <div className="incident-details__row">
              <BdsTypo variant="fs-14" bold="bold">
                Prioridade:
              </BdsTypo>
              <span
                style={{
                  color: getPriorityColor(selectedIncident.priority),
                  fontWeight: "bold",
                }}
              >
                {getPriorityLabel(selectedIncident.priority)}
              </span>
            </div>

            <div className="incident-details__row">
              <BdsTypo variant="fs-14" bold="bold">
                Criado em:
              </BdsTypo>
              <BdsTypo variant="fs-14">
                {new Date(selectedIncident.created_at).toLocaleString("pt-BR")}
              </BdsTypo>
            </div>
          </div>
        </Modal>
      )}
    </>
  );
}
