import { useState } from "react";
import type { FormEvent } from "react";
import {
  BdsInput,
  BdsInputPassword,
  BdsButton,
} from "blip-ds/dist/blip-ds-react";
import type { BdsInputCustomEvent } from "blip-ds/dist/types/components";
import { ValidationError } from "../../../../errors";
import "./LoginForm.scss";

interface LoginFormProps {
  onSubmit: (email: string, password: string) => Promise<void>;
  isLoading?: boolean;
}

export function LoginForm({ onSubmit, isLoading = false }: LoginFormProps) {
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [emailError, setEmailError] = useState("");
  const [passwordError, setPasswordError] = useState("");

  const handleSubmit = async (e: FormEvent) => {
    e.preventDefault();

    setEmailError("");
    setPasswordError("");

    if (!email) {
      setEmailError("Email é obrigatório");
      return;
    }

    if (!password) {
      setPasswordError("Senha é obrigatória");
      return;
    }

    if (!email.includes("@")) {
      setEmailError("Email inválido");
      return;
    }

    if (password.length < 6) {
      setPasswordError("Senha deve ter no mínimo 6 caracteres");
      return;
    }

    try {
      await onSubmit(email, password);
    } catch (error) {
      if (error instanceof ValidationError && error.details?.field) {
        if (error.details.field === "email") {
          setEmailError(error.getMessage());
        } else if (error.details.field === "password") {
          setPasswordError(error.getMessage());
        }
      }
      throw error;
    }
  };

  return (
    <form onSubmit={handleSubmit} className="login-form">
      <div className="login-form__field">
        <BdsInput
          label="Email"
          placeholder="seu@email.com"
          type="email"
          value={email}
          onBdsInput={(e: BdsInputCustomEvent<KeyboardEvent>) =>
            setEmail((e.target as HTMLBdsInputElement).value ?? "")
          }
          danger={!!emailError}
          errorMessage={emailError}
          disabled={isLoading}
        ></BdsInput>
      </div>

      <div className="login-form__field">
        <BdsInputPassword
          label="Senha"
          placeholder="••••••••"
          value={password}
          onInput={(e: FormEvent) =>
            setPassword((e.target as HTMLBdsInputPasswordElement).value || "")
          }
          danger={!!passwordError}
          errorMessage={passwordError}
          disabled={isLoading}
        ></BdsInputPassword>
      </div>

      <div className="login-form__actions">
        <BdsButton
          type="submit"
          variant="primary"
          size="standard"
          disabled={isLoading}
        >
          {isLoading ? "Entrando..." : "Entrar"}
        </BdsButton>
      </div>
    </form>
  );
}
