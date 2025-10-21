import { useState } from "react";
import { useNavigate } from "react-router-dom";
import { BdsTypo } from "blip-ds/dist/blip-ds-react";
import { LoginForm } from "./fragments/LoginForm";
import { authenticate } from "./services/loginService";
import { getWelcomeMessage } from "./helpers";
import { handleError } from "../../utils/errorHandler";
import { useAppDispatch } from "../../hooks/redux";
import { setCredentials } from "../../store/authSlice";
import { getUserAccounts } from "../../services/accountService";
import {
  DEFAULT_ACCOUNTS_PAGE,
  DEFAULT_ACCOUNTS_PER_PAGE,
} from "../../constants/incidents";
import { ROUTES } from "../../constants/routes";
import "./LoginPage.scss";

export function LoginPage() {
  const navigate = useNavigate();
  const dispatch = useAppDispatch();
  const [isLoading, setIsLoading] = useState(false);

  const handleLogin = async (email: string, password: string) => {
    setIsLoading(true);

    try {
      const response = await authenticate({ email, password });

      const accountsResponse = await getUserAccounts(
        DEFAULT_ACCOUNTS_PAGE,
        DEFAULT_ACCOUNTS_PER_PAGE
      );

      dispatch(
        setCredentials({
          user: response.user,
          token: response.token,
          accounts: accountsResponse.accounts,
          currentAccount: accountsResponse.accounts[0] || null,
        })
      );

      navigate(ROUTES.DASHBOARD);
    } catch (error) {
      handleError(error);
    } finally {
      setIsLoading(false);
    }
  };

  return (
    <div className="login-page">
      <div className="login-page__container">
        <div className="login-page__header">
          <BdsTypo variant="fs-32" bold="bold">
            Incident Commander
          </BdsTypo>
          <BdsTypo variant="fs-16" color="ghost">
            {getWelcomeMessage()}
          </BdsTypo>
        </div>

        <div className="login-page__form">
          <LoginForm onSubmit={handleLogin} isLoading={isLoading} />
        </div>

        <div className="login-page__footer">
          <BdsTypo variant="fs-12" color="ghost">
            © 2025 Incident Commander. Todos os direitos reservados.
          </BdsTypo>
        </div>
      </div>
    </div>
  );
}
