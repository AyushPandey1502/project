import React from 'react';
import { X, Filter } from 'lucide-react';

interface SearchFiltersProps {
  filters: Record<string, string>;
  onFiltersChange: (filters: Record<string, string>) => void;
  onApply: () => void;
  onClear?: () => void;
}

export default function SearchFilters({ filters, onFiltersChange, onApply, onClear }: SearchFiltersProps) {
  const mimeTypes = [
    { value: '', label: 'All Types' },
    { value: 'image', label: 'Images' },
    { value: 'video', label: 'Videos' },
    { value: 'audio', label: 'Audio' },
    { value: 'document', label: 'Documents' },
    { value: 'text', label: 'Text & Data' },
    { value: 'archive', label: 'Compressed / Archive' },
    { value: 'executable', label: 'Executable / Script' },
    { value: 'code', label: 'Programming / Source Code' },
    { value: 'database', label: 'Database' },
    { value: 'system', label: 'System / Config' },
  ];

  const sizeRanges = [
    { value: '', label: 'Any Size' },
    { value: '0-1048576', label: 'Up to 1 MB' },
    { value: '1048576-10485760', label: '1 MB - 10 MB' },
    { value: '10485760-104857600', label: '10 MB - 100 MB' },
    { value: '104857600-', label: 'Over 100 MB' },
  ];

  const updateFilter = (key: string, value: string) => {
    const newFilters = { ...filters };
    if (value === '') {
      delete newFilters[key];
    } else {
      newFilters[key] = value;
    }
    onFiltersChange(newFilters);
  };

  const clearFilters = () => {
    onFiltersChange({});
    // If a parent-level onClear is provided, use it to fully reset view state
    if (onClear) {
      onClear();
    } else {
      // Fallback: re-apply with empty filters
      onApply();
    }
  };

  const hasActiveFilters = Object.keys(filters).length > 0;

  const parseSizeRange = (range: string) => {
    if (!range) return {};
    const [min, max] = range.split('-');
    const result: Record<string, string> = {};
    if (min) result.min_size = min;
    if (max) result.max_size = max;
    return result;
  };

  const handleSizeRangeChange = (value: string) => {
    const sizeFilters = parseSizeRange(value);
    const newFilters = { ...filters };
    
    // Remove old size filters
    delete newFilters.min_size;
    delete newFilters.max_size;
    
    // Add new size filters
    Object.assign(newFilters, sizeFilters);
    
    onFiltersChange(newFilters);
  };

  const getCurrentSizeRange = () => {
    const minSize = filters.min_size || '';
    const maxSize = filters.max_size || '';
    if (!minSize && !maxSize) return '';
    return `${minSize}-${maxSize}`;
  };

  return (
    <div className="bg-gray-50 rounded-lg p-4 border border-gray-200">
      <div className="flex items-center justify-between mb-4">
        <div className="flex items-center">
          <Filter className="h-5 w-5 text-gray-500 mr-2" />
          <h3 className="text-sm font-medium text-gray-900">Filters</h3>
        </div>
        {hasActiveFilters && (
          <button
            onClick={clearFilters}
            className="text-sm text-indigo-600 hover:text-indigo-800 font-medium"
          >
            Clear all
          </button>
        )}
      </div>

      <div className="grid grid-cols-1 md:grid-cols-3 gap-4">
        {/* MIME Type Filter */}
        <div>
          <label className="block text-sm font-medium text-gray-700 mb-2">
            File Type
          </label>
          <select
            value={filters.mime_type || ''}
            onChange={(e) => updateFilter('mime_type', e.target.value)}
            className="block w-full border border-gray-300 rounded-lg py-2 px-3 text-sm focus:outline-none focus:ring-2 focus:ring-indigo-500 focus:border-indigo-500"
          >
            {mimeTypes.map((type) => (
              <option key={type.value} value={type.value}>
                {type.label}
              </option>
            ))}
          </select>
        </div>

        {/* Size Filter */}
        <div>
          <label className="block text-sm font-medium text-gray-700 mb-2">
            File Size
          </label>
          <select
            value={getCurrentSizeRange()}
            onChange={(e) => handleSizeRangeChange(e.target.value)}
            className="block w-full border border-gray-300 rounded-lg py-2 px-3 text-sm focus:outline-none focus:ring-2 focus:ring-indigo-500 focus:border-indigo-500"
          >
            {sizeRanges.map((range) => (
              <option key={range.value} value={range.value}>
                {range.label}
              </option>
            ))}
          </select>
        </div>

        {/* Date Range Filter */}
        <div>
          <label className="block text-sm font-medium text-gray-700 mb-2">
            Upload Date
          </label>
          <select
            value={filters.date_range || ''}
            onChange={(e) => updateFilter('date_range', e.target.value)}
            className="block w-full border border-gray-300 rounded-lg py-2 px-3 text-sm focus:outline-none focus:ring-2 focus:ring-indigo-500 focus:border-indigo-500"
          >
            <option value="">Any time</option>
            <option value="today">Today</option>
            <option value="week">This week</option>
            <option value="month">This month</option>
            <option value="year">This year</option>
          </select>
        </div>
      </div>

      {/* Active Filters Display */}
      {hasActiveFilters && (
        <div className="mt-4 pt-4 border-t border-gray-200">
          <div className="flex flex-wrap gap-2">
            {Object.entries(filters).map(([key, value]) => (
              <span
                key={key}
                className="inline-flex items-center px-3 py-1 text-sm bg-indigo-100 text-indigo-700 rounded-full"
              >
                {key.replace('_', ' ')}: {value}
                <button
                  onClick={() => updateFilter(key, '')}
                  className="ml-2 text-indigo-500 hover:text-indigo-700"
                >
                  <X className="h-3 w-3" />
                </button>
              </span>
            ))}
          </div>
        </div>
      )}

      {/* Apply Button */}
      <div className="mt-4 flex justify-end">
        <button
          onClick={onApply}
          className="btn-primary"
        >
          Apply Filters
        </button>
      </div>
    </div>
  );
}