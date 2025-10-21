import { useState, useEffect } from "react";
import { useNavigate } from "react-router-dom";
import {
  BdsTypo,
  BdsButton,
  BdsPagination,
  BdsToast,
  BdsToastContainer,
} from "blip-ds/dist/blip-ds-react";
import { IncidentTable } from "./fragments/IncidentTable";
import { IncidentFilters } from "./fragments/IncidentFilters";
import { CreateIncidentModal } from "./fragments/CreateIncidentModal";
import { AddCommentModal } from "./fragments/AddCommentModal";
import { IncidentListSkeleton } from "../../components/Skeleton";
import {
  getIncidents,
  createIncident,
  updateIncident,
  addIncidentComment,
} from "./services/incidentService";
import type {
  IncidentPriority,
  Incident,
  IncidentStatus,
} from "./types/incident";
import { handleError } from "../../utils/errorHandler";
import {
  useToast,
  useModal,
  useIncidentFilters,
  usePagination,
} from "../../hooks";
import {
  INCIDENTS_PER_PAGE,
  TOAST_MESSAGES,
  UI_LABELS,
} from "../../constants/incidents";
import "./IncidentListPage.scss";

export function IncidentListPage() {
  const navigate = useNavigate();
  const [incidents, setIncidents] = useState<Incident[]>([]);
  const [loading, setLoading] = useState(true);
  const [total, setTotal] = useState(0);

  const { filters, setStatus, setPriority, clearFilters } =
    useIncidentFilters();
  const {
    currentPage,
    totalPages,
    setCurrentPage,
    setTotalPages,
    reset: resetPagination,
  } = usePagination();
  const { toastOpen, toastMessage, toastType, showToast, hideToast } =
    useToast();

  const createModal = useModal();
  const editModal = useModal();
  const addCommentModal = useModal();
  const filtersModal = useModal();

  const [selectedIncident, setSelectedIncident] = useState<Incident | null>(
    null
  );
  const [isSubmitting, setIsSubmitting] = useState(false);

  const loadIncidents = async () => {
    setLoading(true);
    try {
      const response = await getIncidents(
        filters,
        currentPage,
        INCIDENTS_PER_PAGE
      );
      setIncidents(response.incidents);
      setTotalPages(response.total_pages);
      setTotal(response.total);
    } catch (error) {
      handleError(error);
      showToast(TOAST_MESSAGES.INCIDENTS_LOAD_ERROR, "error");
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    loadIncidents();
  }, [filters, currentPage]);

  const handleCreateIncident = () => {
    createModal.openModal();
  };

  const handleShowFilters = () => {
    filtersModal.toggleModal();
  };

  const handleCreateIncidentSubmit = async (data: {
    title: string;
    description: string;
    priority: IncidentPriority;
    status?: IncidentStatus;
  }) => {
    const isEditMode = !!selectedIncident;

    setIsSubmitting(true);
    try {
      if (isEditMode && selectedIncident) {
        const updateData = {
          title: data.title,
          description: data.description,
          priority: data.priority,
          status: data.status,
        };
        await updateIncident(selectedIncident.id, updateData);
        showToast(TOAST_MESSAGES.INCIDENT_UPDATED, "success");
        editModal.closeModal();
        setSelectedIncident(null);
      } else {
        await createIncident(data);
        showToast(TOAST_MESSAGES.INCIDENT_CREATED, "success");
        createModal.closeModal();
      }
      loadIncidents();
    } catch (error) {
      handleError(error);
      showToast(
        isEditMode
          ? TOAST_MESSAGES.INCIDENT_UPDATE_ERROR
          : TOAST_MESSAGES.INCIDENT_CREATE_ERROR,
        "error"
      );
    } finally {
      setIsSubmitting(false);
    }
  };

  const handleViewIncident = (id: string) => {
    navigate(`/incidents/${id}`);
  };

  const handleEditIncident = (id: string) => {
    const incident = incidents.find((inc) => inc.id === id);
    if (incident) {
      setSelectedIncident(incident);
      editModal.openModal();
    }
  };

  const handleAddComment = (id: string) => {
    const incident = incidents.find((inc) => inc.id === id);
    if (incident) {
      setSelectedIncident(incident);
      addCommentModal.openModal();
    }
  };

  const handleAddCommentSubmit = async (content: string) => {
    if (!selectedIncident) return;

    setIsSubmitting(true);
    try {
      await addIncidentComment(selectedIncident.id, { content });
      showToast(TOAST_MESSAGES.COMMENT_ADDED, "success");
      addCommentModal.closeModal();
      setSelectedIncident(null);
      loadIncidents();
    } catch (error) {
      handleError(error);
      showToast(TOAST_MESSAGES.COMMENT_ADD_ERROR, "error");
    } finally {
      setIsSubmitting(false);
    }
  };

  const handleStatusChange = (status: IncidentStatus | undefined) => {
    setStatus(status);
    resetPagination();
  };

  const handlePriorityChange = (priority: IncidentPriority | undefined) => {
    setPriority(priority);
    resetPagination();
  };

  const handleClearFilters = () => {
    clearFilters();
    resetPagination();
  };

  const handlePageChange = (event: CustomEvent) => {
    setCurrentPage((event.detail as { value: number }).value);
  };

  const handleCloseCreateModal = () => {
    createModal.closeModal();
    setSelectedIncident(null);
  };

  const handleCloseEditModal = () => {
    editModal.closeModal();
    setSelectedIncident(null);
  };

  const handleCloseAddCommentModal = () => {
    addCommentModal.closeModal();
    setSelectedIncident(null);
  };

  return (
    <div className="incident-list-page">
      <div className="incident-list-page__header">
        <div>
          <BdsTypo variant="fs-32" bold="bold" margin={false}>
            {UI_LABELS.INCIDENTS}
          </BdsTypo>
          <BdsTypo variant="fs-14" margin={false}>
            {UI_LABELS.TOTAL_INCIDENTS}: {total}{" "}
            {total !== 1
              ? UI_LABELS.INCIDENT_PLURAL
              : UI_LABELS.INCIDENT_SINGULAR}
          </BdsTypo>
        </div>
        <div className="incident-list-page__header-actions">
          <BdsButton
            icon="filter"
            variant="primary"
            size="standard"
            onClick={handleShowFilters}
          ></BdsButton>
          <BdsButton
            icon="plus"
            variant="primary"
            size="standard"
            onClick={handleCreateIncident}
          >
            {UI_LABELS.NEW_INCIDENT}
          </BdsButton>
        </div>
      </div>

      {filtersModal.isOpen && (
        <IncidentFilters
          status={filters.status}
          priority={filters.priority}
          onStatusChange={handleStatusChange}
          onPriorityChange={handlePriorityChange}
          onClearFilters={handleClearFilters}
        />
      )}

      {loading ? (
        <IncidentListSkeleton />
      ) : (
        <>
          <IncidentTable
            incidents={incidents}
            onViewIncident={handleViewIncident}
            onEditIncident={handleEditIncident}
            onAddComment={handleAddComment}
          />

          {totalPages > 1 && (
            <div className="incident-list-page__pagination">
              <BdsPagination
                pages={totalPages}
                onBdsPagination={handlePageChange}
              />
            </div>
          )}
        </>
      )}

      <CreateIncidentModal
        isOpen={createModal.isOpen}
        onClose={handleCloseCreateModal}
        onSubmit={handleCreateIncidentSubmit}
        isLoading={isSubmitting}
      />

      <CreateIncidentModal
        isOpen={editModal.isOpen}
        onClose={handleCloseEditModal}
        onSubmit={handleCreateIncidentSubmit}
        incident={selectedIncident}
        isLoading={isSubmitting}
      />

      <AddCommentModal
        isOpen={addCommentModal.isOpen}
        onClose={handleCloseAddCommentModal}
        onSubmit={handleAddCommentSubmit}
        incidentTitle={selectedIncident?.title}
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
