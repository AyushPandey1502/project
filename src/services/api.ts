import axios from 'axios';
import toast from 'react-hot-toast';

export const API_BASE_URL = import.meta.env.VITE_API_URL || 'http://localhost:8080';

export const apiClient = axios.create({
  baseURL: `${API_BASE_URL}/api/v1`,
  timeout: 30000,
});

// Request interceptor
apiClient.interceptors.request.use(
  (config) => {
    const token = localStorage.getItem('token');
    if (token) {
      config.headers.Authorization = `Bearer ${token}`;
    }
    return config;
  },
  (error) => {
    return Promise.reject(error);
  }
);

// Response interceptor
apiClient.interceptors.response.use(
  (response) => response,
  (error) => {
    console.error('API Error:', error.response?.data || error.message);
    if (error.response?.status === 401) {
      localStorage.removeItem('token');
      window.location.href = '/login';
    } else if (error.response?.status === 429) {
      toast.error('Rate limit exceeded. Please try again later.');
    } else if (error.response?.status === 402) {
      toast.error('Storage quota exceeded. Please upgrade your plan.');
    } else {
      toast.error(error.response?.data?.error || 'An error occurred');
    }
    return Promise.reject(error);
  }
);

export interface FileUploadResponse {
  message: string;
  files: Array<{
    id: number;
    filename: string;
    size_bytes: number;
    mime_type: string;
    created_at: string;
  }>;
}

export interface FileListResponse {
  files: Array<{
    id: number;
    filename: string;
    original_filename: string;
    content_hash: string;
    mime_type: string;
    size_bytes: number;
    uploader_id: number;
    uploader_name: string;
    is_public: boolean;
    download_count: number;
    tags: string[];
    created_at: string;
    updated_at: string;
  }>;
}

export interface StorageStats {
  total_storage_used: number;
  original_storage_used: number;
  storage_saved_bytes: number;
  storage_saved_percent: number;
  file_count: number;
  duplicate_file_count: number;
}

export const fileService = {
  uploadFiles: (files: FileList): Promise<FileUploadResponse> => {
    const formData = new FormData();
    Array.from(files).forEach((file) => {
      formData.append('files', file);
    });
    return apiClient.post('/files/upload', formData, {
      headers: {
        'Content-Type': 'multipart/form-data',
      },
    }).then(response => response.data);
  },

  getFiles: (limit: number = 50, offset: number = 0): Promise<FileListResponse> => {
    // Use trailing slash to match backend route defined as files.GET("/", ...)
    return apiClient.get(`/files/?limit=${limit}&offset=${offset}`).then(response => {
      const data = response?.data ?? { files: [] };
      if (!Array.isArray(data.files)) {
        return { files: [] } as FileListResponse;
      }
      return data as FileListResponse;
    });
  },

  searchFiles: (query: string, filters: Record<string, string> = {}): Promise<FileListResponse> => {
    const params = new URLSearchParams({ q: query });
    Object.entries(filters).forEach(([key, value]) => {
      if (value) params.append(key, value);
    });
    return apiClient.get(`/search?${params.toString()}`).then(response => {
      const data = response?.data ?? { files: [] };
      if (!Array.isArray(data.files)) {
        return { files: [] } as FileListResponse;
      }
      return data as FileListResponse;
    });
  },

  deleteFile: (id: number): Promise<{ message: string }> => {
    return apiClient.delete(`/files/${id}`).then(response => response.data);
  },

  getFile: (id: number) => {
    return apiClient.get(`/files/${id}`).then(response => response.data);
  },

  getUserStats: (): Promise<{ stats: StorageStats }> => {
    return apiClient.get('/users/stats').then(response => response.data);
  },
};

export const adminService = {
  getUsers: (limit: number = 50, offset: number = 0) => {
    return apiClient.get(`/admin/users?limit=${limit}&offset=${offset}`).then(response => response.data);
  },

  getAllFiles: (limit: number = 50, offset: number = 0) => {
    return apiClient.get(`/admin/files?limit=${limit}&offset=${offset}`).then(response => response.data);
  },

  getSystemStats: () => {
    return apiClient.get('/admin/stats').then(response => response.data);
  },

  updateUserQuota: (userId: number, quota: number) => {
    return apiClient.put(`/admin/users/${userId}/quota`, { quota }).then(response => response.data);
  },
};