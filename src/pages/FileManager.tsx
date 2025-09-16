import React, { useState, useEffect, useCallback } from 'react';
import { fileService, FileListResponse } from '../services/api';
import FileUpload from '../components/FileUpload';
import FileList from '../components/FileList';
import SearchFilters from '../components/SearchFilters';
import { Search, Filter, RefreshCw } from 'lucide-react';
import toast from 'react-hot-toast';

export default function FileManager() {
  const [files, setFiles] = useState<FileListResponse['files']>([]);
  const [loading, setLoading] = useState(true);
  const [searching, setSearching] = useState(false);
  const [searchQuery, setSearchQuery] = useState('');
  const [filters, setFilters] = useState<Record<string, string>>({});
  const [showFilters, setShowFilters] = useState(false);

  useEffect(() => {
    loadFiles();
  }, []);

  const loadFiles = async () => {
    try {
      setLoading(true);
      const response = await fileService.getFiles(50, 0);
      setFiles(response.files);
    } catch (error) {
      toast.error('Failed to load files');
    } finally {
      setLoading(false);
    }
  };

  const handleSearch = async () => {
    if (!searchQuery.trim() && Object.keys(filters).length === 0) {
      loadFiles();
      return;
    }

    try {
      setSearching(true);
      const response = await fileService.searchFiles(searchQuery, filters);
      setFiles(response.files);
    } catch (error) {
      toast.error('Search failed');
    } finally {
      setSearching(false);
    }
  };

  const handleFileUpload = useCallback(() => {
    loadFiles(); // Refresh the file list
  }, []);

  const handleFileDelete = useCallback((fileId: number) => {
    setFiles(prevFiles => prevFiles.filter(file => file.id !== fileId));
  }, []);

  return (
    <div className="space-y-6">
      {/* Header */}
      <div className="flex items-center justify-between">
        <h1 className="text-2xl font-bold text-gray-900">File Manager</h1>
        <button
          onClick={loadFiles}
          disabled={loading}
          className="inline-flex items-center px-4 py-2 border border-gray-300 rounded-lg text-sm font-medium text-gray-700 bg-white hover:bg-gray-50 disabled:opacity-50 disabled:cursor-not-allowed transition-colors duration-200"
        >
          <RefreshCw className={`h-4 w-4 mr-2 ${loading ? 'animate-spin' : ''}`} />
          Refresh
        </button>
      </div>

      {/* File Upload */}
      <FileUpload onUploadComplete={handleFileUpload} />

      {/* Search and Filters */}
      <div className="bg-white rounded-lg shadow-sm border border-gray-200 p-6">
        <div className="space-y-4">
          {/* Search bar */}
          <div className="flex items-center space-x-4">
            <div className="flex-1 relative">
              <Search className="absolute left-3 top-3 h-5 w-5 text-gray-400" />
              <input
                type="text"
                placeholder="Search files by name..."
                value={searchQuery}
                onChange={(e) => setSearchQuery(e.target.value)}
                onKeyPress={(e) => e.key === 'Enter' && handleSearch()}
                className="pl-10 pr-4 py-3 w-full border border-gray-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-indigo-500 focus:border-indigo-500"
              />
            </div>
            <button
              onClick={handleSearch}
              disabled={searching}
              className="btn-primary inline-flex items-center"
            >
              {searching ? (
                <>
                  <div className="animate-spin rounded-full h-4 w-4 border-b-2 border-white mr-2"></div>
                  Searching...
                </>
              ) : (
                <>
                  <Search className="h-4 w-4 mr-2" />
                  Search
                </>
              )}
            </button>
            <button
              onClick={() => setShowFilters(!showFilters)}
              className={`inline-flex items-center px-4 py-2 border rounded-lg text-sm font-medium transition-colors duration-200 ${
                showFilters
                  ? 'bg-indigo-100 border-indigo-300 text-indigo-700'
                  : 'bg-white border-gray-300 text-gray-700 hover:bg-gray-50'
              }`}
            >
              <Filter className="h-4 w-4 mr-2" />
              Filters
            </button>
          </div>

          {/* Filters */}
          {showFilters && (
            <SearchFilters
              filters={filters}
              onFiltersChange={setFilters}
              onApply={handleSearch}
              onClear={loadFiles}
            />
          )}
        </div>
      </div>

      {/* File List */}
      <FileList 
        files={files} 
        loading={loading} 
        onFileDelete={handleFileDelete}
      />
    </div>
  );
}