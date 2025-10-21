import { useState } from "react";
import {
  BdsInput,
  BdsInputPassword,
  BdsButton,
} from "blip-ds/dist/blip-ds-react";
import { ValidationError } from "../../../../errors";
import "./RegisterForm.scss";

interface RegisterFormProps {
  onSubmit: (email: string, password: string, name: string) => Promise<void>;
  isLoading: boolean;
}

export function RegisterForm({ onSubmit, isLoading }: RegisterFormProps) {
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [confirmPassword, setConfirmPassword] = useState("");
  const [name, setName] = useState("");
  const [errors, setErrors] = useState<{
    email?: string;
    password?: string;
    confirmPassword?: string;
    name?: string;
  }>({});

  const validateForm = (): boolean => {
    const newErrors: typeof errors = {};

    if (!email || !email.trim()) {
      newErrors.email = "Email é obrigatório";
    } else if (!email.includes("@")) {
      newErrors.email = "Email inválido";
    }

    if (!password) {
      newErrors.password = "Senha é obrigatória";
    } else if (password.length < 8) {
      newErrors.password = "Senha deve ter no mínimo 8 caracteres";
    }

    if (!confirmPassword) {
      newErrors.confirmPassword = "Confirmação de senha é obrigatória";
    } else if (password !== confirmPassword) {
      newErrors.confirmPassword = "As senhas não coincidem";
    }

    if (!name || name.trim().length < 3) {
      newErrors.name = "Nome deve ter no mínimo 3 caracteres";
    }

    setErrors(newErrors);
    return Object.keys(newErrors).length === 0;
  };

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();

    if (!validateForm()) {
      return;
    }

    try {
      await onSubmit(email, password, name);
    } catch (error) {
      if (error instanceof ValidationError) {
        setErrors({ email: error.message });
      }
    }
  };

  return (
    <form onSubmit={handleSubmit} className="register-form">
      <div className="register-form__field">
        <BdsInput
          label="Nome completo"
          placeholder="Digite seu nome"
          value={name}
          onBdsChange={(e) => setName(e.detail.value)}
          danger={!!errors.name}
          errorMessage={errors.name}
        />
      </div>

      <div className="register-form__field">
        <BdsInput
          label="Email"
          type="email"
          placeholder="Digite seu email"
          value={email}
          onBdsChange={(e) => setEmail(e.detail.value)}
          danger={!!errors.email}
          errorMessage={errors.email}
        />
      </div>

      <div className="register-form__field">
        <BdsInputPassword
          label="Senha"
          placeholder="Digite sua senha"
          value={password}
          onBdsInputPasswordChange={(e) => setPassword(e.detail.value)}
          danger={!!errors.password}
          errorMessage={errors.password}
        />
      </div>

      <div className="register-form__field">
        <BdsInputPassword
          label="Confirmar senha"
          placeholder="Digite sua senha novamente"
          value={confirmPassword}
          onBdsInputPasswordChange={(e) => setConfirmPassword(e.detail.value)}
          danger={!!errors.confirmPassword}
          errorMessage={errors.confirmPassword}
        />
      </div>

      <BdsButton
        type="submit"
        variant="primary"
        size="standard"
        disabled={isLoading}
        className="register-form__submit"
      >
        {isLoading ? "Cadastrando..." : "Cadastrar"}
      </BdsButton>
    </form>
  );
}
