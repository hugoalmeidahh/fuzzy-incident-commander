import { useState, useCallback } from "react";

type ToastType = "success" | "error";

interface UseToastReturn {
  toastOpen: boolean;
  toastMessage: string;
  toastType: ToastType;
  showToast: (message: string, type: ToastType) => void;
  hideToast: () => void;
}

export function useToast(autoHideDuration = 5000): UseToastReturn {
  const [toastOpen, setToastOpen] = useState(false);
  const [toastMessage, setToastMessage] = useState("");
  const [toastType, setToastType] = useState<ToastType>("success");

  const showToast = useCallback(
    (message: string, type: ToastType) => {
      setToastMessage(message);
      setToastType(type);
      setToastOpen(true);

      setTimeout(() => {
        setToastOpen(false);
      }, autoHideDuration);
    },
    [autoHideDuration]
  );

  const hideToast = useCallback(() => {
    setToastOpen(false);
  }, []);

  return {
    toastOpen,
    toastMessage,
    toastType,
    showToast,
    hideToast,
  };
}
