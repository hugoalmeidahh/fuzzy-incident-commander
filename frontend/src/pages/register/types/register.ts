/**
 * Types e interfaces para Register
 */

export interface RegisterCredentials {
  email: string;
  password: string;
  name: string;
}

export interface RegisterResponse {
  token: string;
  user: {
    id: number;
    email: string;
    name: string;
    thumbnail?: string;
  };
}
