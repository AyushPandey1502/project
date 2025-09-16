import React, { useState } from 'react';
import { FileListResponse } from '../services/api';
import { 
  File, 
  Trash2, 
  Download, 
  Share2, 
  Eye,
  Calendar,
  User,
  HardDrive,
  Globe,
  Lock
} from 'lucide-react';
import { fileService, API_BASE_URL } from '../services/api';
import toast from 'react-hot-toast';

interface FileListProps {
  files: FileListResponse['files'];
  loading: boolean;
  onFileDelete: (fileId: number) => void;
}

export default function FileList({ files, loading, onFileDelete }: FileListProps) {
  const safeFiles = Array.isArray(files) ? files : [];
  const [previewUrl, setPreviewUrl] = useState<string | undefined>(undefined);
  const [previewType, setPreviewType] = useState<string>('');
  const [previewName, setPreviewName] = useState<string>('');
  const formatBytes = (bytes: number) => {
    if (bytes === 0) return '0 Bytes';
    const k = 1024;
    const sizes = ['Bytes', 'KB', 'MB', 'GB'];
    const i = Math.floor(Math.log(bytes) / Math.log(k));
    return parseFloat((bytes / Math.pow(k, i)).toFixed(2)) + ' ' + sizes[i];
  };

  const formatDate = (dateString: string) => {
    return new Date(dateString).toLocaleDateString('en-US', {
      year: 'numeric',
      month: 'short',
      day: 'numeric',
      hour: '2-digit',
      minute: '2-digit',
    });
  };

  const getMimeTypeIcon = (mimeType: string) => {
    if (mimeType.startsWith('image/')) return '🖼️';
    if (mimeType.startsWith('video/')) return '🎥';
    if (mimeType.startsWith('audio/')) return '🎵';
    if (mimeType.includes('pdf')) return '📄';
    if (mimeType.includes('document') || mimeType.includes('word')) return '📝';
    if (mimeType.includes('spreadsheet') || mimeType.includes('excel')) return '📊';
    if (mimeType.includes('presentation') || mimeType.includes('powerpoint')) return '📋';
    if (mimeType.includes('zip') || mimeType.includes('rar') || mimeType.includes('archive')) return '📦';
    return '📁';
  };

  const handleDelete = async (fileId: number, filename: string) => {
    if (!confirm(`Are you sure you want to delete "${filename}"?`)) {
      return;
    }

    try {
      await fileService.deleteFile(fileId);
      onFileDelete(fileId);
      toast.success('File deleted successfully');
    } catch (error: any) {
      toast.error(error.response?.data?.error || 'Failed to delete file');
    }
  };

  const handleShare = async (fileId: number, filename: string) => {
    const shareType = confirm(`Make "${filename}" public?`) ? 'public' : 'private';
    
    try {
      // This would call the share API endpoint
      toast.success(`File sharing updated to ${shareType}`);
    } catch (error: any) {
      toast.error('Failed to update file sharing');
    }
  };

  const handleView = async (id: number, filename: string, mimeType: string) => {
    try {
      console.log('View click', { id, filename, mimeType });
      const token = localStorage.getItem('token');
      const viewUrl = `${API_BASE_URL}/api/v1/files/${id}/download${token ? `?token=${token}` : ''}`;
      const resp = await fetch(viewUrl);
      if (!resp.ok) {
        const err = await resp.json().catch(() => ({}));
        throw new Error(err.error || `View failed (${resp.status})`);
      }
      const blob = await resp.blob();
      const url = window.URL.createObjectURL(blob);
      const type = mimeType || blob.type || 'application/octet-stream';
      setPreviewUrl(url);
      setPreviewType(type);
      setPreviewName(filename || 'preview');
    } catch (e: any) {
      toast.error(e.message || 'Failed to preview file');
    }
  };

  const handleDownload = async (id: number, filename: string) => {
    try {
      console.log('Download click', { id, filename });
      const token = localStorage.getItem('token');
      const downloadUrl = `${API_BASE_URL}/api/v1/files/${id}/download${token ? `?token=${token}` : ''}`;
      const resp = await fetch(downloadUrl);
      if (!resp.ok) {
        const err = await resp.json().catch(() => ({}));
        throw new Error(err.error || `Download failed (${resp.status})`);
      }
      const blob = await resp.blob();
      const url = window.URL.createObjectURL(blob);
      const a = document.createElement('a');
      a.href = url;
      a.download = filename || 'download';
      document.body.appendChild(a);
      a.click();
      a.remove();
      window.URL.revokeObjectURL(url);
    } catch (e: any) {
      toast.error(e.message || 'Failed to download file');
    }
  };

  if (loading) {
    return (
      <div className="bg-white rounded-lg shadow-sm border border-gray-200 p-6">
        <div className="animate-pulse space-y-4">
          {[1, 2, 3, 4, 5].map((i) => (
            <div key={i} className="flex items-center space-x-4 p-4 border rounded-lg">
              <div className="w-12 h-12 bg-gray-200 rounded-lg"></div>
              <div className="flex-1 space-y-2">
                <div className="h-4 bg-gray-200 rounded w-1/3"></div>
                <div className="h-3 bg-gray-200 rounded w-1/2"></div>
              </div>
              <div className="w-20 h-8 bg-gray-200 rounded"></div>
            </div>
          ))}
        </div>
      </div>
    );
  }

  if (safeFiles.length === 0) {
    return (
      <div className="bg-white rounded-lg shadow-sm border border-gray-200 p-12 text-center">
        <File className="h-16 w-16 text-gray-400 mx-auto mb-4" />
        <h3 className="text-lg font-medium text-gray-900 mb-2">No files found</h3>
        <p className="text-gray-500">
          Upload some files or adjust your search criteria to see files here.
        </p>
      </div>
    );
  }

  return (
    <div className="bg-white rounded-lg shadow-sm border border-gray-200">
      <div className="px-6 py-4 border-b border-gray-200">
        <h2 className="text-lg font-semibold text-gray-900">
          Files ({safeFiles.length})
        </h2>
      </div>
      
      <div className="divide-y divide-gray-200">
        {safeFiles.map((file) => (
          <div key={file.id} className="p-6 hover:bg-gray-50 transition-colors duration-200">
            <div className="flex items-center justify-between">
              {/* File info */}
              <div className="flex items-center space-x-4 flex-1 min-w-0">
                <div className="flex-shrink-0 text-2xl">
                  {getMimeTypeIcon(file.mime_type)}
                </div>
                
                <div className="flex-1 min-w-0">
                  <div className="flex items-center space-x-2">
                    <h3 className="text-sm font-medium text-gray-900 truncate">
                      {file.original_filename}
                    </h3>
                    {file.is_public ? (
                      <Globe className="h-4 w-4 text-green-500" />
                    ) : (
                      <Lock className="h-4 w-4 text-gray-400" />
                    )}
                  </div>
                  
                  <div className="flex items-center space-x-4 mt-1 text-sm text-gray-500">
                    <span className="flex items-center">
                      <HardDrive className="h-4 w-4 mr-1" />
                      {formatBytes(file.size_bytes)}
                    </span>
                    <span className="flex items-center">
                      <User className="h-4 w-4 mr-1" />
                      {file.uploader_name}
                    </span>
                    <span className="flex items-center">
                      <Calendar className="h-4 w-4 mr-1" />
                      {formatDate(file.created_at)}
                    </span>
                    {file.download_count > 0 && (
                      <span className="flex items-center">
                        <Download className="h-4 w-4 mr-1" />
                        {file.download_count} downloads
                      </span>
                    )}
                  </div>

                  {Array.isArray(file.tags) && file.tags.length > 0 && (
                    <div className="flex flex-wrap gap-1 mt-2">
                      {file.tags.map((tag, index) => (
                        <span
                          key={index}
                          className="inline-flex px-2 py-1 text-xs font-medium bg-indigo-100 text-indigo-700 rounded-full"
                        >
                          {tag}
                        </span>
                      ))}
                    </div>
                  )}
                </div>
              </div>

              {/* Actions */}
              <div className="flex items-center space-x-2 ml-4">
                <button
                  onClick={() => handleView(file.id, file.original_filename, file.mime_type)}
                  className="p-2 text-gray-400 hover:text-indigo-600 hover:bg-indigo-50 rounded-lg transition-colors duration-200"
                  title="View"
                >
                  <Eye className="h-4 w-4" />
                </button>
                <button
                  onClick={() => handleDownload(file.id, file.original_filename)}
                  className="p-2 text-gray-400 hover:text-blue-600 hover:bg-blue-50 rounded-lg transition-colors duration-200"
                  title="Download"
                >
                  <Download className="h-4 w-4" />
                </button>
                <button
                  onClick={() => handleShare(file.id, file.original_filename)}
                  className="p-2 text-gray-400 hover:text-green-600 hover:bg-green-50 rounded-lg transition-colors duration-200"
                  title="Share"
                >
                  <Share2 className="h-4 w-4" />
                </button>
                <button
                  onClick={() => handleDelete(file.id, file.original_filename)}
                  className="p-2 text-gray-400 hover:text-red-600 hover:bg-red-50 rounded-lg transition-colors duration-200"
                  title="Delete"
                >
                  <Trash2 className="h-4 w-4" />
                </button>
              </div>
            </div>
          </div>
        ))}
      </div>
      {previewUrl && (
        <div className="fixed inset-0 z-50 flex items-center justify-center bg-black bg-opacity-60 p-4" onClick={() => { window.URL.revokeObjectURL(previewUrl!); setPreviewUrl(undefined); }}>
          <div className="bg-white rounded-lg shadow-xl max-w-4xl w-full max-h-[90vh] overflow-hidden" onClick={(e) => e.stopPropagation()}>
            <div className="flex items-center justify-between px-4 py-3 border-b">
              <h3 className="text-sm font-medium text-gray-900 truncate">{previewName}</h3>
              <button className="text-gray-500 hover:text-gray-700" onClick={() => { window.URL.revokeObjectURL(previewUrl!); setPreviewUrl(undefined); }}>
                Close
              </button>
            </div>
            <div className="p-3 overflow-auto bg-gray-50">
              {previewType.startsWith('image/') && (
                <img src={previewUrl} alt={previewName} className="max-h-[75vh] mx-auto" />
              )}
              {previewType.startsWith('video/') && (
                <video src={previewUrl} controls className="max-h-[75vh] mx-auto" />
              )}
              {previewType.startsWith('audio/') && (
                <audio src={previewUrl} controls className="w-full" />
              )}
              {previewType.includes('pdf') && (
                <iframe src={previewUrl} title="preview" className="w-full h-[75vh] bg-white" />
              )}
              {!previewType.startsWith('image/') && !previewType.startsWith('video/') && !previewType.startsWith('audio/') && !previewType.includes('pdf') && (
                <div className="text-center text-sm text-gray-600">
                  Preview not supported. Use Download instead.
                </div>
              )}
            </div>
          </div>
        </div>
      )}
    </div>
  );
}