import { useState, useEffect } from "react";
import { useParams, useNavigate } from "react-router-dom";
import {
  BdsButton,
  BdsLoadingSpinner,
  BdsToast,
  BdsToastContainer,
  BdsTypo,
} from "blip-ds/dist/blip-ds-react";
import { IncidentInfo } from "./fragments/IncidentInfo";
import { CommentsSection } from "./fragments/CommentsSection";
import { AddCommentForm } from "./fragments/AddCommentForm";
import { UpdateStatusModal } from "./fragments/UpdateStatusModal";
import {
  getIncidentById,
  getIncidentComments,
  addIncidentComment,
  updateIncidentStatus,
} from "./services/incidentService";
import type {
  Incident,
  IncidentComment,
  IncidentStatus,
} from "./types/incident";
import { handleError } from "../../utils/errorHandler";
import { NotFoundError } from "../../errors";
import { useToast, useModal } from "../../hooks";
import { TOAST_MESSAGES, UI_LABELS } from "../../constants/incidents";
import { ROUTES } from "../../constants/routes";
import "./IncidentDetailPage.scss";

export function IncidentDetailPage() {
  const { id } = useParams<{ id: string }>();
  const navigate = useNavigate();

  const [incident, setIncident] = useState<Incident | null>(null);
  const [comments, setComments] = useState<IncidentComment[]>([]);
  const [loading, setLoading] = useState(true);
  const [isSubmitting, setIsSubmitting] = useState(false);

  const { toastOpen, toastMessage, toastType, showToast, hideToast } =
    useToast();
  const updateModal = useModal();

  const loadIncidentData = async () => {
    if (!id) return;

    setLoading(true);
    try {
      const [incidentData, commentsData] = await Promise.all([
        getIncidentById(id),
        getIncidentComments(id),
      ]);

      if (!incidentData) {
        throw new NotFoundError("Incidente", id);
      }

      setIncident(incidentData);
      setComments(commentsData);
    } catch (error) {
      handleError(error);
      navigate(ROUTES.INCIDENTS);
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    loadIncidentData();
  }, [id]);

  const handleBack = () => {
    navigate("/incidents");
  };

  const handleUpdateStatus = () => {
    updateModal.openModal();
  };

  const handleUpdateStatusSubmit = async (status: IncidentStatus) => {
    if (!incident) return;

    setIsSubmitting(true);
    try {
      await updateIncidentStatus(incident.id, { status });
      showToast(TOAST_MESSAGES.STATUS_UPDATED, "success");
      updateModal.closeModal();
      loadIncidentData();
    } catch (error) {
      handleError(error);
      showToast(TOAST_MESSAGES.STATUS_UPDATE_ERROR, "error");
    } finally {
      setIsSubmitting(false);
    }
  };

  const handleAddComment = async (content: string) => {
    if (!id) return;

    setIsSubmitting(true);
    try {
      await addIncidentComment(id, { content });
      showToast(TOAST_MESSAGES.COMMENT_ADDED, "success");
      loadIncidentData();
    } catch (error) {
      handleError(error);
      showToast(TOAST_MESSAGES.COMMENT_ADD_ERROR, "error");
    } finally {
      setIsSubmitting(false);
    }
  };

  if (loading) {
    return (
      <div className="incident-detail-page__loading">
        {/* @ts-expect-error - Props corretas do blip-ds, erro de tipagem */}
        <BdsLoadingSpinner size="large" />
      </div>
    );
  }

  if (!incident) {
    return null;
  }

  return (
    <div className="incident-detail-page">
      <div className="incident-detail-page__header">
        <BdsButton
          variant="tertiary"
          size="short"
          icon="arrow-left"
          onClick={handleBack}
        >
          {UI_LABELS.BACK}
        </BdsButton>
        <BdsTypo variant="fs-20" bold="bold">
          {UI_LABELS.INCIDENT_DETAILS}
        </BdsTypo>
      </div>

      <div className="incident-detail-page__content">
        <IncidentInfo incident={incident} onUpdateStatus={handleUpdateStatus} />

        <div className="incident-detail-page__add-comment">
          <AddCommentForm
            onSubmit={handleAddComment}
            isLoading={isSubmitting}
          />
        </div>

        <div className="incident-detail-page__comments">
          <CommentsSection comments={comments || []} />
        </div>
      </div>

      <UpdateStatusModal
        isOpen={updateModal.isOpen}
        onClose={updateModal.closeModal}
        onSubmit={handleUpdateStatusSubmit}
        currentStatus={incident.status}
        incidentTitle={incident.title}
        incidentDescription={incident.description}
        isLoading={isSubmitting}
      />

      <BdsToastContainer
        position="top-right"
      >
        <BdsToast
          open={toastOpen}
          onBdsToastClose={hideToast}
          type={toastType}
        >
          {toastMessage}
        </BdsToast>
      </BdsToastContainer>
    </div>
  );
}
