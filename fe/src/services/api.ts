import axios from 'axios';

const API_URL = process.env.REACT_APP_API_URL || 'http://localhost:8080';
const CASBIN_URL = 'http://localhost:8081';

export interface Organization {
  id: string;
  name: string;
  created_at: string;
}

export interface User {
  id: string;
  name: string;
  email: string;
  org_id: string;
  role: string;
  blocked: boolean;
}

export interface Document {
  id: string;
  title: string;
  content: string;
  org_id: string;
  owner_id: string;
  created_at: string;
}

export interface Stats {
  organizations: number;
  users: number;
  documents: number;
}

export interface Policy {
  policy: string[];
}

export interface Role {
  user: string;
  role: string;
}

export interface GraphData {
  nodes: Array<{
    id: string;
    label: string;
    props: any;
  }>;
  links: Array<{
    source: string;
    target: string;
    type: string;
  }>;
}

const api = {
  // Organizations
  getOrganizations: () => axios.get<Organization[]>(`${API_URL}/organizations`),
  createOrganization: (data: { name: string }) => 
    axios.post<Organization>(`${API_URL}/organizations`, data),

  // Users
  getUsers: () => axios.get<User[]>(`${API_URL}/users`),
  createUser: (data: Omit<User, 'id'>) => 
    axios.post<User>(`${API_URL}/users`, data),
  updateUserRole: (id: string, role: string) =>
    axios.put(`${API_URL}/users/${id}/role`, { role }),
  blockUser: (id: string, blocked: boolean) =>
    axios.put(`${API_URL}/users/${id}/block`, { blocked }),

  // Documents
  getDocuments: () => axios.get<Document[]>(`${API_URL}/documents`),
  createDocument: (data: Omit<Document, 'id' | 'created_at'>, userId: string) =>
    axios.post<Document>(`${API_URL}/documents`, data, {
      headers: { 'X-User-ID': userId }
    }),
  getDocument: (id: string, userId: string) =>
    axios.get<Document>(`${API_URL}/documents/${id}`, {
      headers: { 'X-User-ID': userId }
    }),
  updateDocument: (id: string, data: Partial<Document>, userId: string) =>
    axios.put(`${API_URL}/documents/${id}`, data, {
      headers: { 'X-User-ID': userId }
    }),
  deleteDocument: (id: string, userId: string) =>
    axios.delete(`${API_URL}/documents/${id}`, {
      headers: { 'X-User-ID': userId }
    }),

  // Stats
  getStats: () => axios.get<Stats>(`${API_URL}/stats`),

  // Casbin - Policies
  getPolicies: () => axios.get(`${CASBIN_URL}/policies`),
  addPolicy: (policy: string[]) => 
    axios.post(`${CASBIN_URL}/policies`, { policy }),
  removePolicy: (policy: string[]) =>
    axios.delete(`${CASBIN_URL}/policies`, { data: { policy } }),

  // Casbin - Roles
  getRoles: () => axios.get(`${CASBIN_URL}/roles`),
  addRole: (user: string, role: string) =>
    axios.post(`${CASBIN_URL}/roles`, { user, role }),
  removeRole: (user: string, role: string) =>
    axios.delete(`${CASBIN_URL}/roles`, { data: { user, role } }),

  // Graph
  getGraph: () => axios.get<GraphData>(`${CASBIN_URL}/graph`),
};

export default api;
