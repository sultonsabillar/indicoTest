import axios from 'axios';
import { User, CreateUserData } from '../types';

const API_BASE_URL = 'https://jsonplaceholder.typicode.com';

const api = axios.create({
  baseURL: API_BASE_URL,
  headers: {
    'Content-Type': 'application/json',
  },
});

export const userApi = {
  // Get all users
  getUsers: async (): Promise<User[]> => {
    const response = await api.get<User[]>('/users');
    return response.data;
  },

  // Get users with filter (client-side filtering since JSONPlaceholder doesn't support query params)
  getUsersFiltered: async (name?: string): Promise<User[]> => {
    const response = await api.get<User[]>('/users');
    if (name) {
      return response.data.filter((user: User) => 
        user.name.toLowerCase().includes(name.toLowerCase())
      );
    }
    return response.data;
  },

  // Create new user
  createUser: async (userData: CreateUserData): Promise<User> => {
    const response = await api.post<User>('/users', userData);
    return response.data;
  },

  // Update user
  updateUser: async (id: number, userData: Partial<User>): Promise<User> => {
    const response = await api.put<User>(`/users/${id}`, userData);
    return response.data;
  },

  // Delete user
  deleteUser: async (id: number): Promise<void> => {
    await api.delete(`/users/${id}`);
  },
};
