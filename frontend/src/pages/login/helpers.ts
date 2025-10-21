/**
 * Helpers específicos da página de login
 */

/**
 * Formata email para exibição (oculta parte do email)
 * Exemplo: "usuario@email.com" -> "us***@email.com"
 */
export function formatEmailForDisplay(email: string): string {
  if (!email || !email.includes("@")) return email;

  const [username, domain] = email.split("@");
  const maskedUsername =
    username.length > 3 ? username.substring(0, 2) + "***" : "***";

  return `${maskedUsername}@${domain}`;
}

/**
 * Extrai o nome de usuário do email
 * Exemplo: "usuario@email.com" -> "usuario"
 */
export function getUsernameFromEmail(email: string): string {
  if (!email || !email.includes("@")) return email;
  return email.split("@")[0];
}

/**
 * Valida se o email tem formato corporativo
 */
export function isCorporateEmail(email: string): boolean {
  if (!email || !email.includes("@")) return false;

  const corporateDomains = ["blip.ai", "take.net", "blip.com.br"];

  const domain = email.split("@")[1];
  return corporateDomains.some((corpDomain) => domain.includes(corpDomain));
}

/**
 * Gera mensagem de boas-vindas baseada no horário
 */
export function getWelcomeMessage(): string {
  const hour = new Date().getHours();

  if (hour >= 5 && hour < 12) {
    return "Bom dia!";
  } else if (hour >= 12 && hour < 18) {
    return "Boa tarde!";
  } else {
    return "Boa noite!";
  }
}
