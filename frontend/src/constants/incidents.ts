export const INCIDENTS_PER_PAGE = 10;
export const MAX_INCIDENTS_FOR_STATS = 1000;
export const TOAST_AUTO_HIDE_DURATION = 5000;
export const DEFAULT_PAGE = 1;
export const DEFAULT_PAGINATION_SIZE = 10;
export const DEFAULT_ACCOUNTS_PAGE = 1;
export const DEFAULT_ACCOUNTS_PER_PAGE = 10;
export const DEFAULT_AVERAGE_RESOLUTION_TIME = "2h 30min";
export const DEFAULT_NA_VALUE = "N/A";
export const DEFAULT_SLA_PERCENTAGE = 0;
export const DEFAULT_PERCENTAGE_DECIMALS = 1;
export const DEFAULT_NUMBER_DECIMALS = 2;
export const LOCALE_PT_BR = "pt-BR";

export const TEXTAREA_ROWS = {
  COMMENT: 3,
  DESCRIPTION: 5,
  MODAL: 5,
} as const;

export const TOAST_MESSAGES = {
  INCIDENT_CREATED: "Incidente criado com sucesso!",
  INCIDENT_UPDATED: "Incidente atualizado com sucesso!",
  INCIDENT_UPDATE_ERROR: "Erro ao atualizar incidente",
  INCIDENT_CREATE_ERROR: "Erro ao criar incidente",
  INCIDENTS_LOAD_ERROR: "Erro ao carregar incidentes",
  COMMENT_ADDED: "Comentário adicionado com sucesso!",
  COMMENT_ADD_ERROR: "Erro ao adicionar comentário",
  STATUS_UPDATED: "Status atualizado com sucesso!",
  STATUS_UPDATE_ERROR: "Erro ao atualizar status",
} as const;

export const VALIDATION_MESSAGES = {
  TITLE_REQUIRED: "Título é obrigatório",
  DESCRIPTION_REQUIRED: "Descrição é obrigatória",
  COMMENT_REQUIRED: "O comentário não pode estar vazio",
  COMMENT_ADD_ERROR: "Erro ao enviar comentário. Tente novamente.",
} as const;

export const UI_LABELS = {
  INCIDENTS: "Incidentes",
  TOTAL_INCIDENTS: "Total",
  INCIDENT_SINGULAR: "incidente",
  INCIDENT_PLURAL: "incidentes",
  NEW_INCIDENT: "Novo Incidente",
  VIEW_DETAILS: "Visualizar detalhes",
  EDIT_INCIDENT: "Editar incidente",
  ADD_COMMENT: "Adicionar comentário",
  EXPAND_COMMENTS: "Expandir comentários",
  COLLAPSE_COMMENTS: "Recolher comentários",
  NO_COMMENTS: "Nenhum comentário ainda. Seja o primeiro a comentar!",
  COMMENTS: "Comentários",
  DESCRIPTION: "Descrição",
  CREATED_BY: "Criado por",
  ASSIGNED_TO: "Responsável",
  NOT_ASSIGNED: "Não atribuído",
  CREATION_DATE: "Data de Criação",
  LAST_UPDATE: "Última Atualização",
  STATUS: "Status",
  PRIORITY: "Prioridade",
  BACK: "Voltar",
  INCIDENT_DETAILS: "Detalhes do Incidente",
  UPDATE_STATUS: "Atualizar Status",
  SEND: "Enviar",
  SENDING: "Enviando...",
  CANCEL: "Cancelar",
  CREATE: "Criar Incidente",
  CREATING: "Criando...",
  UPDATE: "Atualizar Incidente",
  UPDATING: "Atualizando...",
  EDIT_INCIDENT_TITLE: "Editar Incidente",
  NEW_INCIDENT_TITLE: "Novo Incidente",
  TITLE: "Título",
  TITLE_PLACEHOLDER: "Digite o título do incidente",
  DESCRIPTION_PLACEHOLDER: "Descreva o incidente em detalhes...",
  COMMENT_PLACEHOLDER: "Adicionar comentário...",
  ALL_STATUS: "Todos",
  ALL_PRIORITIES: "Todas",
} as const;
