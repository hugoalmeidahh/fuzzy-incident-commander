import {
  createBrowserRouter,
  RouterProvider,
  Navigate,
} from "react-router-dom";
import { ErrorBoundary } from "../components/ErrorBoundary";
import { Layout } from "../layouts/Layout";
import { LoginPage } from "../pages/login/LoginPage";
import { RegisterPage } from "../pages/register/RegisterPage";
import { DashboardPage } from "../pages/dashboard/DashboardPage";
import { IncidentListPage } from "../pages/incident/IncidentListPage";
import { IncidentDetailPage } from "../pages/incident/IncidentDetailPage";
import { ErrorPage } from "../pages/error/ErrorPage";
import { ROUTES } from "../constants/routes";
import "../styles/_global.scss";

const router = createBrowserRouter([
  {
    path: "/",
    element: <Navigate to={ROUTES.LOGIN} replace />,
  },
  {
    path: ROUTES.LOGIN,
    element: <LoginPage />,
  },
  {
    path: ROUTES.REGISTER,
    element: <RegisterPage />,
  },
  {
    path: "/",
    element: (
      <ErrorBoundary>
        <Layout />
      </ErrorBoundary>
    ),
    errorElement: <ErrorPage />,
    children: [
      {
        path: "dashboard",
        element: <DashboardPage />,
        loader: async () => {
          await new Promise((resolve) => setTimeout(resolve, 100));
          return { message: "Dashboard carregado" };
        },
      },
      {
        path: "incidents",
        children: [
          {
            index: true,
            element: <IncidentListPage />,
            loader: async () => {
              await new Promise((resolve) => setTimeout(resolve, 100));
              return {
                incidents: [
                  { id: "1", title: "Incident 1", status: "open" },
                  { id: "2", title: "Incident 2", status: "resolved" },
                ],
              };
            },
          },
          {
            path: ":id",
            element: <IncidentDetailPage />,
            loader: async ({ params }) => {
              await new Promise((resolve) => setTimeout(resolve, 100));
              return {
                incident: {
                  id: params.id,
                  title: `Incident ${params.id}`,
                  status: "open",
                  description: "Detalhes do incident",
                },
              };
            },
          },
        ],
      },
    ],
  },
]);

export function AppRouter() {
  return <RouterProvider router={router} />;
}
