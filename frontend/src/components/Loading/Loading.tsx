import { BdsSpinner, BdsTypo } from "blip-ds/dist/blip-ds-react";
import "./Loading.scss";

interface LoadingProps {
  message?: string;
  size?: "small" | "medium" | "large";
}

export function Loading({
  message = "Carregando...",
  size = "medium",
}: LoadingProps) {
  return (
    <div className="loading-container">
      <BdsSpinner size={size} />
      {message && (
        <BdsTypo variant="fs-14" color="ghost" className="loading-message">
          {message}
        </BdsTypo>
      )}
    </div>
  );
}
