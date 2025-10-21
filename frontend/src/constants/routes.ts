export const ROUTES = {
  LOGIN: "/login",
  REGISTER: "/register",
  DASHBOARD: "/dashboard",
  INCIDENTS: "/incidents",
  INCIDENT_DETAIL: (id: string) => `/incidents/${id}`,
} as const;
