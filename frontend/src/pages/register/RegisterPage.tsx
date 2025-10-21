import { useState } from "react";
import { useNavigate } from "react-router-dom";
import { BdsTypo } from "blip-ds/dist/blip-ds-react";
import { RegisterForm } from "./fragments/RegisterForm";
import { register } from "./services/registerService";
import { handleError } from "../../utils/errorHandler";
import { useAppDispatch } from "../../hooks/redux";
import { setCredentials } from "../../store/authSlice";
import { getUserAccounts } from "../../services/accountService";
import "./RegisterPage.scss";

export function RegisterPage() {
  const navigate = useNavigate();
  const dispatch = useAppDispatch();
  const [isLoading, setIsLoading] = useState(false);

  const handleRegister = async (
    email: string,
    password: string,
    name: string
  ) => {
    setIsLoading(true);

    try {
      const response = await register({ email, password, name });

      const accountsResponse = await getUserAccounts(1, 10);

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
    <div className="register-page">
      <div className="register-page__container">
        <div className="register-page__header">
          <BdsTypo variant="fs-32" bold="bold">
            Criar conta
          </BdsTypo>
          <BdsTypo variant="fs-16" margin={false}>
            Preencha os dados para se cadastrar
          </BdsTypo>
        </div>

        <RegisterForm onSubmit={handleRegister} isLoading={isLoading} />

        <div className="register-page__footer">
          <BdsTypo variant="fs-14" color="ghost">
            Já tem uma conta?{" "}
            <a href={ROUTES.LOGIN} className="register-page__link">
              Faça login
            </a>
          </BdsTypo>
        </div>
      </div>
    </div>
  );
}
