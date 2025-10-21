import type { Incident, IncidentComment } from "../types/incident";

export const mockIncidents: Incident[] = [
  {
    id: "1",
    title: "Falha na API de autenticação",
    description:
      "Usuários não conseguem fazer login. Erro 500 ao tentar autenticar.",
    status: "open",
    priority: "high",
    created_at: new Date(Date.now() - 2 * 60 * 60 * 1000).toISOString(),
    updated_at: new Date(Date.now() - 2 * 60 * 60 * 1000).toISOString(),
    created_by: "admin@blip.ai",
    assigned_to: "dev@blip.ai",
    is_read: false,
  },
  {
    id: "2",
    title: "Lentidão no dashboard",
    description:
      "Dashboard está muito lento ao carregar dados. Tempo de resposta acima de 5s.",
    status: "in_progress",
    priority: "medium",
    created_at: new Date(Date.now() - 5 * 60 * 60 * 1000).toISOString(),
    updated_at: new Date(Date.now() - 1 * 60 * 60 * 1000).toISOString(),
    created_by: "user@blip.ai",
    assigned_to: "backend@blip.ai",
    is_read: false,
  },
  {
    id: "3",
    title: "Erro ao enviar mensagem",
    description:
      "Mensagens não estão sendo enviadas via WhatsApp. Erro de conexão com API externa.",
    status: "resolved",
    priority: "critical",
    created_at: new Date(Date.now() - 24 * 60 * 60 * 1000).toISOString(),
    updated_at: new Date(Date.now() - 12 * 60 * 60 * 1000).toISOString(),
    created_by: "support@blip.ai",
    assigned_to: "dev@blip.ai",
    is_read: true,
  },
  {
    id: "4",
    title: "Botão de logout não funciona",
    description:
      "Usuários não conseguem fazer logout. Botão não responde ao clique.",
    status: "open",
    priority: "low",
    created_at: new Date(Date.now() - 3 * 60 * 60 * 1000).toISOString(),
    updated_at: new Date(Date.now() - 3 * 60 * 60 * 1000).toISOString(),
    created_by: "user@blip.ai",
    is_read: false,
  },
  {
    id: "5",
    title: "Relatório de vendas com dados incorretos",
    description:
      "Relatório mensal está mostrando valores incorretos. Diferença de 15%.",
    status: "in_progress",
    priority: "high",
    created_at: new Date(Date.now() - 12 * 60 * 60 * 1000).toISOString(),
    updated_at: new Date(Date.now() - 6 * 60 * 60 * 1000).toISOString(),
    created_by: "manager@blip.ai",
    assigned_to: "data@blip.ai",
    is_read: false,
  },
  {
    id: "6",
    title: "Notificação não está sendo exibida",
    description:
      "Usuários não estão recebendo notificações push. Sistema está silencioso.",
    status: "cancelled",
    priority: "medium",
    created_at: new Date(Date.now() - 48 * 60 * 60 * 1000).toISOString(),
    updated_at: new Date(Date.now() - 36 * 60 * 60 * 1000).toISOString(),
    created_by: "user@blip.ai",
    assigned_to: "dev@blip.ai",
    is_read: true,
  },
  {
    id: "7",
    title: "Upload de arquivo falha",
    description:
      "Upload de arquivos maiores que 10MB está falhando com erro de timeout.",
    status: "open",
    priority: "medium",
    created_at: new Date(Date.now() - 1 * 60 * 60 * 1000).toISOString(),
    updated_at: new Date(Date.now() - 1 * 60 * 60 * 1000).toISOString(),
    created_by: "user@blip.ai",
    is_read: false,
  },
  {
    id: "8",
    title: "Integração com CRM desatualizada",
    description:
      "Dados do CRM não estão sendo sincronizados há 2 dias. Integração parada.",
    status: "resolved",
    priority: "high",
    created_at: new Date(Date.now() - 72 * 60 * 60 * 1000).toISOString(),
    updated_at: new Date(Date.now() - 48 * 60 * 60 * 1000).toISOString(),
    created_by: "admin@blip.ai",
    assigned_to: "integration@blip.ai",
    is_read: true,
  },
];

export const mockComments: Record<string, IncidentComment[]> = {
  "1": [
    {
      id: "c1",
      incident_id: "1",
      content: "Investigando o erro no servidor de autenticação.",
      created_at: new Date(Date.now() - 1 * 60 * 60 * 1000).toISOString(),
      created_by: "dev@blip.ai",
    },
  ],
  "2": [
    {
      id: "c2",
      incident_id: "2",
      content: "Identificado problema de query no banco de dados.",
      created_at: new Date(Date.now() - 2 * 60 * 60 * 1000).toISOString(),
      created_by: "backend@blip.ai",
    },
    {
      id: "c3",
      incident_id: "2",
      content: "Aplicando otimização nas consultas.",
      created_at: new Date(Date.now() - 1 * 60 * 60 * 1000).toISOString(),
      created_by: "backend@blip.ai",
    },
  ],
};
