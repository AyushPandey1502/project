import React, { useState, useEffect } from 'react';
import { useAuth } from '../contexts/AuthContext';
import { fileService, StorageStats } from '../services/api';
import {
  Files,
  HardDrive,
  TrendingUp,
  Users,
  Download,
  Upload,
  Database,
  BarChart3,
} from 'lucide-react';
import toast from 'react-hot-toast';

interface StatCard {
  title: string;
  value: string;
  subtitle: string;
  icon: React.ElementType;
  color: string;
}

export default function Dashboard() {
  const { user } = useAuth();
  const [stats, setStats] = useState<StorageStats | null>(null);
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    loadStats();
  }, []);

  const loadStats = async () => {
    try {
      const response = await fileService.getUserStats();
      setStats(response.stats);
    } catch (error) {
      toast.error('Failed to load statistics');
    } finally {
      setLoading(false);
    }
  };

  const formatBytes = (bytes: number) => {
    if (bytes === 0) return '0 Bytes';
    const k = 1024;
    const sizes = ['Bytes', 'KB', 'MB', 'GB'];
    const i = Math.floor(Math.log(bytes) / Math.log(k));
    return parseFloat((bytes / Math.pow(k, i)).toFixed(2)) + ' ' + sizes[i];
  };

  const statCards: StatCard[] = [
    {
      title: 'Total Files',
      value: stats?.file_count?.toString() || '0',
      subtitle: `${stats?.duplicate_file_count || 0} duplicates saved`,
      icon: Files,
      color: 'bg-blue-500',
    },
    {
      title: 'Storage Used',
      value: formatBytes(stats?.total_storage_used || 0),
      subtitle: `of ${formatBytes(user?.storage_quota || 0)} quota`,
      icon: HardDrive,
      color: 'bg-green-500',
    },
    {
      title: 'Storage Saved',
      value: formatBytes(stats?.storage_saved_bytes || 0),
      subtitle: `${stats?.storage_saved_percent?.toFixed(1) || 0}% through deduplication`,
      icon: TrendingUp,
      color: 'bg-purple-500',
    },
    {
      title: 'Original Size',
      value: formatBytes(stats?.original_storage_used || 0),
      subtitle: 'Without deduplication',
      icon: Database,
      color: 'bg-orange-500',
    },
  ];

  if (loading) {
    return (
      <div className="flex items-center justify-center h-64">
        <div className="animate-spin rounded-full h-12 w-12 border-b-2 border-indigo-600"></div>
      </div>
    );
  }

  return (
    <div className="space-y-6">
      {/* Header */}
      <div className="bg-gradient-to-r from-indigo-600 to-purple-600 rounded-xl p-6 text-white sticky top-0 z-10">
        <h1 className="text-3xl font-bold mb-2">
          Welcome back, {user?.username}!
        </h1>
        <p className="text-indigo-100">
          Here's an overview of your file vault and storage usage.
        </p>
      </div>

      {/* Stats Grid */}
      <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-6">
        {statCards.map((card, index) => {
          const Icon = card.icon;
          return (
            <div
              key={index}
              className="bg-white rounded-lg shadow-sm border border-gray-200 p-6 hover-scale"
            >
              <div className="flex items-center justify-between">
                <div className="flex-1">
                  <p className="text-sm font-medium text-gray-600">{card.title}</p>
                  <p className="text-2xl font-bold text-gray-900 mt-1">{card.value}</p>
                  <p className="text-sm text-gray-500 mt-1">{card.subtitle}</p>
                </div>
                <div className={`p-3 rounded-lg ${card.color}`}>
                  <Icon className="h-6 w-6 text-white" />
                </div>
              </div>
            </div>
          );
        })}
      </div>

      {/* Storage Usage Chart */}
      <div className="bg-white rounded-lg shadow-sm border border-gray-200 p-6">
        <h3 className="text-lg font-semibold text-gray-900 mb-4 flex items-center">
          <BarChart3 className="h-5 w-5 mr-2 text-indigo-600" />
          Storage Usage Overview
        </h3>

        <div className="space-y-4">
          {/* Storage quota visualization */}
          <div>
            <div className="flex justify-between items-center mb-2">
              <span className="text-sm font-medium text-gray-700">Current Usage</span>
              <span className="text-sm text-gray-500">
                {((user?.storage_used || 0) / (user?.storage_quota || 1) * 100).toFixed(1)}%
              </span>
            </div>
            <div className="w-full bg-gray-200 rounded-full h-3">
              <div
                className="bg-gradient-to-r from-indigo-500 to-purple-500 h-3 rounded-full transition-all duration-300"
                style={{
                  width: `${Math.min(100, ((user?.storage_used || 0) / (user?.storage_quota || 1)) * 100)}%`,
                }}
              />
            </div>
          </div>

          {/* Deduplication savings */}
          {stats && stats.storage_saved_bytes > 0 && (
            <div>
              <div className="flex justify-between items-center mb-2">
                <span className="text-sm font-medium text-gray-700">Deduplication Savings</span>
                <span className="text-sm text-gray-500">
                  {stats.storage_saved_percent.toFixed(1)}%
                </span>
              </div>
              <div className="w-full bg-gray-200 rounded-full h-3">
                <div
                  className="bg-gradient-to-r from-green-500 to-emerald-500 h-3 rounded-full transition-all duration-300"
                  style={{ width: `${Math.min(100, stats.storage_saved_percent)}%` }}
                />
              </div>
            </div>
          )}
        </div>

        {/* Quick actions */}
        <div className="mt-6 pt-6 border-t border-gray-200">
          <h4 className="text-sm font-medium text-gray-700 mb-3">Quick Actions</h4>
          <div className="flex flex-wrap gap-3">
            <button
              onClick={() => window.location.href = '/files'}
              className="inline-flex items-center px-4 py-2 border border-gray-300 rounded-lg text-sm font-medium text-gray-700 bg-white hover:bg-gray-50 transition-colors duration-200"
            >
              <Upload className="h-4 w-4 mr-2" />
              Upload Files
            </button>
            <button
              onClick={() => window.location.href = '/files'}
              className="inline-flex items-center px-4 py-2 border border-gray-300 rounded-lg text-sm font-medium text-gray-700 bg-white hover:bg-gray-50 transition-colors duration-200"
            >
              <Files className="h-4 w-4 mr-2" />
              Browse Files
            </button>
            {user?.role === 'admin' && (
              <button
                onClick={() => window.location.href = '/admin'}
                className="inline-flex items-center px-4 py-2 border border-gray-300 rounded-lg text-sm font-medium text-gray-700 bg-white hover:bg-gray-50 transition-colors duration-200"
              >
                <Users className="h-4 w-4 mr-2" />
                Admin Panel
              </button>
            )}
          </div>
        </div>
      </div>

      {/* Recent activity placeholder */}
      <div className="bg-white rounded-lg shadow-sm border border-gray-200 p-6">
        <h3 className="text-lg font-semibold text-gray-900 mb-4">Recent Activity</h3>
        <div className="text-center py-8">
          <div className="bg-gray-100 rounded-full p-3 mx-auto w-12 h-12 flex items-center justify-center mb-4">
            <Download className="h-6 w-6 text-gray-400" />
          </div>
          <p className="text-gray-500">
            Activity logging will be implemented in a future version
          </p>
        </div>
      </div>
    </div>
  );
}