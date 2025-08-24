export interface User {
  id: number;
  name: string;
  email: string;
  company: {
    name: string;
    catchPhrase: string;
    bs: string;
  };
}

export interface CreateUserData {
  name: string;
  email: string;
  company?: {
    name: string;
    catchPhrase: string;
    bs: string;
  };
}

export interface SnackbarState {
  open: boolean;
  message: string;
  severity: 'success' | 'error' | 'warning' | 'info';
}

export interface FormErrors {
  name?: string;
  email?: string;
}
