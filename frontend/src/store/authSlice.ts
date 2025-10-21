import { createSlice } from "@reduxjs/toolkit";
import type { PayloadAction } from "@reduxjs/toolkit";

interface User {
  id: number;
  email: string;
  name: string;
  thumbnail?: string;
}

interface Account {
  id: number;
  name: string;
}

interface AuthState {
  user: User | null;
  token: string | null;
  isAuthenticated: boolean;
  accounts: Account[];
  currentAccount: Account | null;
}

const initialState: AuthState = {
  user: null,
  token: null,
  isAuthenticated: false,
  accounts: [],
  currentAccount: null,
};

const authSlice = createSlice({
  name: "auth",
  initialState,
  reducers: {
    setCredentials: (
      state,
      action: PayloadAction<{
        user: User;
        token: string;
        accounts?: Account[];
        currentAccount?: Account;
      }>
    ) => {
      state.user = action.payload.user;
      state.token = action.payload.token;
      state.isAuthenticated = true;
      state.accounts = action.payload.accounts || [];
      state.currentAccount = action.payload.currentAccount || null;

      localStorage.setItem("token", action.payload.token);
      localStorage.setItem("user_data", JSON.stringify(action.payload.user));
      if (action.payload.accounts) {
        localStorage.setItem(
          "accounts",
          JSON.stringify(action.payload.accounts)
        );
      }
      if (action.payload.currentAccount) {
        localStorage.setItem(
          "current_account",
          JSON.stringify(action.payload.currentAccount)
        );
      }
    },
    logout: (state) => {
      state.user = null;
      state.token = null;
      state.isAuthenticated = false;
      state.accounts = [];
      state.currentAccount = null;

      localStorage.removeItem("token");
      localStorage.removeItem("user_data");
      localStorage.removeItem("accounts");
      localStorage.removeItem("current_account");
    },
    setCurrentAccount: (state, action: PayloadAction<Account>) => {
      state.currentAccount = action.payload;
      localStorage.setItem("current_account", JSON.stringify(action.payload));
    },
    initializeAuth: (state) => {
      try {
        const token = localStorage.getItem("token");
        const userData = localStorage.getItem("user_data");
        const accountsData = localStorage.getItem("accounts");
        const currentAccountData = localStorage.getItem("current_account");

        if (token && userData) {
          state.token = token;
          state.user = JSON.parse(userData);
          state.isAuthenticated = true;

          if (accountsData) {
            try {
              state.accounts = JSON.parse(accountsData);
            } catch {
              state.accounts = [];
            }
          }
          if (currentAccountData) {
            try {
              state.currentAccount = JSON.parse(currentAccountData);
            } catch {
              state.currentAccount = null;
            }
          }
        }
      } catch {
        localStorage.removeItem("token");
        localStorage.removeItem("user_data");
        localStorage.removeItem("accounts");
        localStorage.removeItem("current_account");
      }
    },
  },
});

export const { setCredentials, logout, initializeAuth, setCurrentAccount } =
  authSlice.actions;
export default authSlice.reducer;
