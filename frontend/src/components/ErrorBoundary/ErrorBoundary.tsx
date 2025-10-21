import { Component, ReactNode } from "react";
import {
  BdsButton,
  BdsTypo,
  BdsCard,
  BdsCardBody,
} from "blip-ds/dist/blip-ds-react";
import "./ErrorBoundary.scss";

interface Props {
  children: ReactNode;
  fallback?: ReactNode;
  onError?: (error: Error, errorInfo: React.ErrorInfo) => void;
}

interface State {
  hasError: boolean;
  error: Error | null;
  errorInfo: React.ErrorInfo | null;
}

export class ErrorBoundary extends Component<Props, State> {
  constructor(props: Props) {
    super(props);
    this.state = {
      hasError: false,
      error: null,
      errorInfo: null,
    };
  }

  static getDerivedStateFromError(error: Error): Partial<State> {
    return { hasError: true, error };
  }

  componentDidCatch(error: Error, errorInfo: React.ErrorInfo) {
    if (process.env.NODE_ENV === "development") {
      console.error("Error capturado pelo Error Boundary:", error);
      console.error("Error Info:", errorInfo);
    }

    if (this.props.onError) {
      this.props.onError(error, errorInfo);
    }


    this.setState({
      error,
      errorInfo,
    });
  }

  handleReset = () => {
    this.setState({
      hasError: false,
      error: null,
      errorInfo: null,
    });
  };

  handleReload = () => {
    window.location.reload();
  };

  render() {
    if (this.state.hasError) {
      if (this.props.fallback) {
        return this.props.fallback;
      }

      return (
        <div className="error-boundary">
          <BdsCard className="error-boundary__card">
            <BdsCardBody>
              <div className="error-boundary__content">
                <div className="error-boundary__icon">
                  <BdsTypo variant="fs-64" bold="bold">
                    ⚠️
                  </BdsTypo>
                </div>

                <BdsTypo
                  variant="fs-32"
                  bold="bold"
                  className="error-boundary__title"
                >
                  Ops! Algo deu errado
                </BdsTypo>

                <BdsTypo variant="fs-16" className="error-boundary__message">
                  Desculpe pelo inconveniente. Ocorreu um erro inesperado. Nossa
                  equipe foi notificada e está trabalhando para resolver o
                  problema.
                </BdsTypo>

                {process.env.NODE_ENV === "development" && this.state.error && (
                  <div className="error-boundary__details">
                    <BdsTypo variant="fs-14" bold="bold">
                      Detalhes do erro (modo desenvolvimento):
                    </BdsTypo>
                    <pre className="error-boundary__error-message">
                      {this.state.error.toString()}
                    </pre>
                    {this.state.errorInfo && (
                      <pre className="error-boundary__error-stack">
                        {this.state.errorInfo.componentStack}
                      </pre>
                    )}
                  </div>
                )}

                <div className="error-boundary__actions">
                  <BdsButton
                    variant="primary"
                    size="standard"
                    onClick={this.handleReset}
                  >
                    Tentar Novamente
                  </BdsButton>
                  <BdsButton
                    variant="secondary"
                    size="standard"
                    onClick={this.handleReload}
                  >
                    Recarregar Página
                  </BdsButton>
                </div>

                <BdsTypo variant="fs-12" className="error-boundary__help">
                  Se o problema persistir, entre em contato com o suporte.
                </BdsTypo>
              </div>
            </BdsCardBody>
          </BdsCard>
        </div>
      );
    }

    return this.props.children;
  }
}
