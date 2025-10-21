import { LOCALE_PT_BR, DEFAULT_NUMBER_DECIMALS } from "../constants/incidents";

export function formatCurrency(value: number): string {
  return new Intl.NumberFormat(LOCALE_PT_BR, {
    style: "currency",
    currency: "BRL",
  }).format(value);
}

export function formatNumber(
  value: number,
  decimals: number = DEFAULT_NUMBER_DECIMALS
): string {
  return new Intl.NumberFormat(LOCALE_PT_BR, {
    minimumFractionDigits: decimals,
    maximumFractionDigits: decimals,
  }).format(value);
}

export function toTitleCase(text: string): string {
  return text
    .split(" ")
    .map((word) => word.charAt(0).toUpperCase() + word.slice(1).toLowerCase())
    .join(" ");
}
