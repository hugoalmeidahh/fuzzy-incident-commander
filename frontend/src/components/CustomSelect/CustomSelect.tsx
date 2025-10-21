import { BdsTypo } from "blip-ds/dist/blip-ds-react";
import "./CustomSelect.scss";

interface CustomSelectOption {
  value: string;
  label: string;
}

interface CustomSelectProps {
  label?: string;
  value: string;
  options: CustomSelectOption[];
  onChange: (value: string) => void;
  placeholder?: string;
  disabled?: boolean;
  error?: boolean;
  errorMessage?: string;
  required?: boolean;
}

export function CustomSelect({
  label,
  value,
  options,
  onChange,
  placeholder = "Selecione uma opção",
  disabled = false,
  error = false,
  errorMessage,
  required = false,
}: CustomSelectProps) {
  const handleChange = (e: React.ChangeEvent<HTMLSelectElement>) => {
    onChange(e.target.value);
  };

  return (
    <div className="custom-select">
      {label && (
        <label className="custom-select__label">
          <BdsTypo variant="fs-14" bold="bold" margin={false}>
            {label}
            {required && <span className="custom-select__required">*</span>}
          </BdsTypo>
        </label>
      )}
      <div className="custom-select__wrapper">
        <select
          className={`custom-select__native ${
            error ? "custom-select__native--error" : ""
          }`}
          value={value}
          onChange={handleChange}
          disabled={disabled}
        >
          {placeholder && <option value="">{placeholder}</option>}
          {options.map((option) => (
            <option key={option.value} value={option.value}>
              {option.label}
            </option>
          ))}
        </select>
        <div className="custom-select__icon">
          <svg
            width="16"
            height="16"
            viewBox="0 0 16 16"
            fill="none"
            xmlns="http://www.w3.org/2000/svg"
          >
            <path
              d="M4 6L8 10L12 6"
              stroke="currentColor"
              strokeWidth="1.5"
              strokeLinecap="round"
              strokeLinejoin="round"
            />
          </svg>
        </div>
      </div>
      {error && errorMessage && (
        <div className="custom-select__error">
          <BdsTypo variant="fs-12" margin={false}>
            {errorMessage}
          </BdsTypo>
        </div>
      )}
    </div>
  );
}
