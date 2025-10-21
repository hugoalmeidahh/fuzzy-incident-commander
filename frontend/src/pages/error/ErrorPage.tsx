import { useRouteError, Link } from "react-router-dom";
import "./ErrorPage.scss";

export function ErrorPage() {
  const error = useRouteError() as Error & {
    status?: number;
    statusText?: string;
  };

  return (
    <div className="error-page">
      <div className="error-page__container">
        <h1 className="error-page__title">{error.status || "Erro"}</h1>
        <h2 className="error-page__subtitle">
          {error.statusText || error.message || "Algo deu errado"}
        </h2>
        <p className="error-page__message">
          Desculpe, ocorreu um erro inesperado.
        </p>
        <Link to="/" className="error-page__button">
          Voltar para o Dashboard
        </Link>
      </div>
    </div>
  );
}
