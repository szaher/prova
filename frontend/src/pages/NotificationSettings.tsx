import { useState } from 'react';
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import { useAuth } from '../hooks/useAuth';
import { notificationsApi } from '../services/api';
import { NotificationPrefs } from '../components/NotificationPrefs';
import type { NotificationConfig } from '../types';

export function NotificationSettingsPage() {
  const { hasRole } = useAuth();
  const queryClient = useQueryClient();

  const isAdmin = hasRole('admin');

  const { data: adminConfig, isLoading: adminLoading } = useQuery({
    queryKey: ['admin-notification-config'],
    queryFn: () => notificationsApi.getAdminConfig(),
    enabled: isAdmin,
  });

  const [localConfig, setLocalConfig] = useState<NotificationConfig | null>(null);

  // Sync fetched config to local state when loaded
  const config = localConfig ?? adminConfig ?? null;

  const updateAdminMutation = useMutation({
    mutationFn: (cfg: NotificationConfig) => notificationsApi.updateAdminConfig(cfg),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['admin-notification-config'] });
    },
  });

  const handleAdminToggle = (field: keyof NotificationConfig) => {
    if (!config) return;
    const updated = { ...config, [field]: !config[field] };
    setLocalConfig(updated);
    updateAdminMutation.mutate(updated);
  };

  const handleDigestScheduleChange = (schedule: string) => {
    if (!config) return;
    const updated = { ...config, digest_schedule: schedule };
    setLocalConfig(updated);
    updateAdminMutation.mutate(updated);
  };

  return (
    <div style={{ maxWidth: '900px', margin: '0 auto', padding: '24px' }}>
      <h1 style={{ fontSize: '1.75rem', fontWeight: 700, marginBottom: '8px' }}>Notification Settings</h1>
      <p style={{ color: '#6b7280', marginBottom: '24px' }}>
        Configure how you want to be notified about experiment changes.
      </p>

      {/* User preferences */}
      <div
        style={{
          backgroundColor: 'white',
          border: '1px solid #e5e7eb',
          borderRadius: '8px',
          padding: '24px',
          marginBottom: '24px',
        }}
      >
        <h2 style={{ fontSize: '1.25rem', fontWeight: 600, marginBottom: '16px' }}>Your Preferences</h2>
        <NotificationPrefs />
      </div>

      {/* Admin config */}
      {isAdmin && (
        <div
          style={{
            backgroundColor: 'white',
            border: '1px solid #e5e7eb',
            borderRadius: '8px',
            padding: '24px',
          }}
        >
          <h2 style={{ fontSize: '1.25rem', fontWeight: 600, marginBottom: '16px' }}>
            Admin Configuration
          </h2>
          <p style={{ color: '#6b7280', fontSize: '0.875rem', marginBottom: '20px' }}>
            System-wide notification channel settings. Only visible to administrators.
          </p>

          {adminLoading ? (
            <div style={{ color: '#666' }}>Loading admin config...</div>
          ) : config ? (
            <div style={{ display: 'flex', flexDirection: 'column', gap: '16px' }}>
              {/* Email Enabled */}
              <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
                <div>
                  <div style={{ fontWeight: 500 }}>Email Notifications</div>
                  <div style={{ fontSize: '0.875rem', color: '#6b7280' }}>
                    Enable email delivery for all users
                  </div>
                </div>
                <button
                  onClick={() => handleAdminToggle('email_enabled')}
                  disabled={updateAdminMutation.isPending}
                  style={{
                    width: '44px',
                    height: '24px',
                    borderRadius: '12px',
                    border: 'none',
                    backgroundColor: config.email_enabled ? '#3b82f6' : '#d1d5db',
                    cursor: updateAdminMutation.isPending ? 'not-allowed' : 'pointer',
                    position: 'relative',
                    transition: 'background-color 0.2s',
                  }}
                >
                  <span
                    style={{
                      display: 'block',
                      width: '18px',
                      height: '18px',
                      borderRadius: '50%',
                      backgroundColor: 'white',
                      position: 'absolute',
                      top: '3px',
                      left: config.email_enabled ? '23px' : '3px',
                      transition: 'left 0.2s',
                      boxShadow: '0 1px 3px rgba(0,0,0,0.2)',
                    }}
                  />
                </button>
              </div>

              {/* Slack Enabled */}
              <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
                <div>
                  <div style={{ fontWeight: 500 }}>Slack Notifications</div>
                  <div style={{ fontSize: '0.875rem', color: '#6b7280' }}>
                    Enable Slack delivery for all users
                  </div>
                </div>
                <button
                  onClick={() => handleAdminToggle('slack_enabled')}
                  disabled={updateAdminMutation.isPending}
                  style={{
                    width: '44px',
                    height: '24px',
                    borderRadius: '12px',
                    border: 'none',
                    backgroundColor: config.slack_enabled ? '#3b82f6' : '#d1d5db',
                    cursor: updateAdminMutation.isPending ? 'not-allowed' : 'pointer',
                    position: 'relative',
                    transition: 'background-color 0.2s',
                  }}
                >
                  <span
                    style={{
                      display: 'block',
                      width: '18px',
                      height: '18px',
                      borderRadius: '50%',
                      backgroundColor: 'white',
                      position: 'absolute',
                      top: '3px',
                      left: config.slack_enabled ? '23px' : '3px',
                      transition: 'left 0.2s',
                      boxShadow: '0 1px 3px rgba(0,0,0,0.2)',
                    }}
                  />
                </button>
              </div>

              {/* Digest Schedule */}
              <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
                <div>
                  <div style={{ fontWeight: 500 }}>Digest Schedule</div>
                  <div style={{ fontSize: '0.875rem', color: '#6b7280' }}>
                    How often to send digest notifications
                  </div>
                </div>
                <select
                  value={config.digest_schedule}
                  onChange={(e) => handleDigestScheduleChange(e.target.value)}
                  disabled={updateAdminMutation.isPending}
                  style={{
                    padding: '6px 12px',
                    border: '1px solid #d1d5db',
                    borderRadius: '6px',
                    fontSize: '0.875rem',
                    backgroundColor: 'white',
                  }}
                >
                  <option value="daily">Daily</option>
                  <option value="weekly">Weekly</option>
                  <option value="biweekly">Bi-weekly</option>
                  <option value="monthly">Monthly</option>
                </select>
              </div>
            </div>
          ) : (
            <div style={{ color: '#666' }}>Unable to load admin configuration.</div>
          )}
        </div>
      )}
    </div>
  );
}
