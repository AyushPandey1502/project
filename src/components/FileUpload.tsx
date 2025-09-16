import React, { useCallback, useState } from 'react';
import { useDropzone } from 'react-dropzone';
import { fileService } from '../services/api';
import { Upload, X, Check, AlertCircle } from 'lucide-react';
import toast from 'react-hot-toast';

interface FileUploadProps {
  onUploadComplete: () => void;
}

interface UploadingFile {
  file: File;
  progress: number;
  status: 'uploading' | 'success' | 'error';
  error?: string;
}

export default function FileUpload({ onUploadComplete }: FileUploadProps) {
  const [uploadingFiles, setUploadingFiles] = useState<UploadingFile[]>([]);
  const [dragActive, setDragActive] = useState(false);

  const onDrop = useCallback(async (acceptedFiles: File[]) => {
    // Initialize upload tracking
    const newUploadingFiles: UploadingFile[] = acceptedFiles.map(file => ({
      file,
      progress: 0,
      status: 'uploading',
    }));

    setUploadingFiles(prev => [...prev, ...newUploadingFiles]);

    try {
      // Create FileList-like object
      const fileList = {
        length: acceptedFiles.length,
        item: (index: number) => acceptedFiles[index] || null,
        [Symbol.iterator]: function* () {
          for (let i = 0; i < this.length; i++) {
            yield this.item(i)!;
          }
        },
      } as FileList;

      // Simulate progress updates
      const progressInterval = setInterval(() => {
        setUploadingFiles(prev => 
          prev.map(uf => 
            uf.status === 'uploading' 
              ? { ...uf, progress: Math.min(90, uf.progress + Math.random() * 20) }
              : uf
          )
        );
      }, 300);

      // Upload files
      const response = await fileService.uploadFiles(fileList);
      
      clearInterval(progressInterval);

      // Mark all as successful
      setUploadingFiles(prev => 
        prev.map(uf => ({ ...uf, progress: 100, status: 'success' as const }))
      );

      toast.success(`${response.files.length} file(s) uploaded successfully!`);
      onUploadComplete();

      // Clear successful uploads after delay
      setTimeout(() => {
        setUploadingFiles(prev => prev.filter(uf => uf.status !== 'success'));
      }, 3000);

    } catch (error: any) {
      // Mark all as failed
      setUploadingFiles(prev => 
        prev.map(uf => ({
          ...uf, 
          status: 'error' as const, 
          error: error.response?.data?.error || 'Upload failed'
        }))
      );

      toast.error(error.response?.data?.error || 'Upload failed');
    }
  }, [onUploadComplete]);

  const { getRootProps, getInputProps, isDragActive } = useDropzone({
    onDrop,
    onDragEnter: () => setDragActive(true),
    onDragLeave: () => setDragActive(false),
    multiple: true,
    maxSize: 10 * 1024 * 1024, // 10MB
  });

  const removeFile = (index: number) => {
    setUploadingFiles(prev => prev.filter((_, i) => i !== index));
  };

  const formatBytes = (bytes: number) => {
    if (bytes === 0) return '0 Bytes';
    const k = 1024;
    const sizes = ['Bytes', 'KB', 'MB', 'GB'];
    const i = Math.floor(Math.log(bytes) / Math.log(k));
    return parseFloat((bytes / Math.pow(k, i)).toFixed(2)) + ' ' + sizes[i];
  };

  return (
    <div className="space-y-4">
      {/* Upload dropzone */}
      <div
        {...getRootProps()}
        className={`
          border-2 border-dashed rounded-lg p-8 text-center cursor-pointer transition-all duration-300
          ${isDragActive || dragActive
            ? 'border-indigo-400 bg-indigo-50'
            : 'border-gray-300 hover:border-indigo-400 hover:bg-gray-50'
          }
        `}
      >
        <input {...getInputProps()} />
        <Upload className="h-12 w-12 text-gray-400 mx-auto mb-4" />
        <h3 className="text-lg font-medium text-gray-900 mb-2">
          Drop files here or click to browse
        </h3>
        <p className="text-gray-500">
          Support for multiple files up to 10MB each
        </p>
      </div>

      {/* Upload progress */}
      {uploadingFiles.length > 0 && (
        <div className="bg-white rounded-lg border border-gray-200 divide-y divide-gray-200">
          <div className="px-4 py-3 bg-gray-50">
            <h4 className="text-sm font-medium text-gray-900">
              Uploading Files ({uploadingFiles.length})
            </h4>
          </div>
          <div className="max-h-64 overflow-y-auto">
            {uploadingFiles.map((uploadFile, index) => (
              <div key={index} className="px-4 py-3 flex items-center space-x-3">
                <div className="flex-shrink-0">
                  {uploadFile.status === 'uploading' && (
                    <div className="animate-spin rounded-full h-5 w-5 border-b-2 border-indigo-600"></div>
                  )}
                  {uploadFile.status === 'success' && (
                    <Check className="h-5 w-5 text-green-500" />
                  )}
                  {uploadFile.status === 'error' && (
                    <AlertCircle className="h-5 w-5 text-red-500" />
                  )}
                </div>

                <div className="flex-1 min-w-0">
                  <div className="flex items-center justify-between">
                    <p className="text-sm font-medium text-gray-900 truncate">
                      {uploadFile.file.name}
                    </p>
                    <button
                      onClick={() => removeFile(index)}
                      className="text-gray-400 hover:text-gray-600"
                    >
                      <X className="h-4 w-4" />
                    </button>
                  </div>
                  <div className="flex items-center justify-between text-sm text-gray-500">
                    <span>{formatBytes(uploadFile.file.size)}</span>
                    <span>
                      {uploadFile.status === 'error' 
                        ? uploadFile.error 
                        : `${uploadFile.progress}%`
                      }
                    </span>
                  </div>
                  {uploadFile.status === 'uploading' && (
                    <div className="mt-1 w-full bg-gray-200 rounded-full h-1">
                      <div
                        className="bg-indigo-600 h-1 rounded-full transition-all duration-300 upload-progress"
                        style={{ width: `${uploadFile.progress}%` }}
                      />
                    </div>
                  )}
                </div>
              </div>
            ))}
          </div>
        </div>
      )}
    </div>
  );
}