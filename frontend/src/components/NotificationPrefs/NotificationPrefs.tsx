import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import { notificationsApi } from '../../services/api';
import type { NotificationPreference, NotificationChannel, NotificationEventType } from '../../types';

const EVENT_TYPES: { key: NotificationEventType; label: string }[] = [
  { key: 'status_change', label: 'Status Change' },
  { key: 'decision', label: 'Decision' },
  { key: 'comment', label: 'Comment' },
  { key: 'metric_update', label: 'Metric Update' },
  { key: 'ownership_change', label: 'Ownership Change' },
  { key: 'stale_warning', label: 'Stale Warning' },
];

const CHANNELS: { key: NotificationChannel; label: string }[] = [
  { key: 'email', label: 'Email' },
  { key: 'slack', label: 'Slack' },
  { key: 'digest', label: 'Digest' },
];

export function NotificationPrefs() {
  const queryClient = useQueryClient();

  const { data: preferences, isLoading } = useQuery({
    queryKey: ['notification-preferences'],
    queryFn: () => notificationsApi.getPreferences(),
  });

  const updateMutation = useMutation({
    mutationFn: (prefs: NotificationPreference[]) =>
      notificationsApi.updatePreferences(prefs),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['notification-preferences'] });
    },
  });

  const isEnabled = (eventType: NotificationEventType, channel: NotificationChannel): boolean => {
    if (!preferences) return false;
    const pref = preferences.find(
      (p) => p.event_type === eventType && p.channel === channel
    );
    return pref?.enabled ?? false;
  };

  const handleToggle = (eventType: NotificationEventType, channel: NotificationChannel) => {
    if (!preferences) return;

    const updatedPrefs = [...preferences];
    const idx = updatedPrefs.findIndex(
      (p) => p.event_type === eventType && p.channel === channel
    );

    if (idx >= 0) {
      updatedPrefs[idx] = { ...updatedPrefs[idx], enabled: !updatedPrefs[idx].enabled };
    } else {
      // Create a new preference entry
      updatedPrefs.push({
        id: '',
        user_id: '',
        channel,
        event_type: eventType,
        enabled: true,
        created_at: '',
        updated_at: '',
      });
    }

    updateMutation.mutate(updatedPrefs);
  };

  if (isLoading) {
    return <div style={{ padding: '20px', textAlign: 'center', color: '#666' }}>Loading preferences...</div>;
  }

  return (
    <div style={{ overflowX: 'auto' }}>
      <table style={{ width: '100%', borderCollapse: 'collapse', backgroundColor: 'white' }}>
        <thead>
          <tr style={{ backgroundColor: '#f9fafb', borderBottom: '2px solid #e5e7eb' }}>
            <th
              style={{
                padding: '12px 16px',
                textAlign: 'left',
                fontSize: '0.875rem',
                fontWeight: 600,
                color: '#374151',
              }}
            >
              Event Type
            </th>
            {CHANNELS.map((ch) => (
              <th
                key={ch.key}
                style={{
                  padding: '12px 16px',
                  textAlign: 'center',
                  fontSize: '0.875rem',
                  fontWeight: 600,
                  color: '#374151',
                }}
              >
                {ch.label}
              </th>
            ))}
          </tr>
        </thead>
        <tbody>
          {EVENT_TYPES.map((evt) => (
            <tr key={evt.key} style={{ borderBottom: '1px solid #e5e7eb' }}>
              <td
                style={{
                  padding: '12px 16px',
                  fontSize: '0.875rem',
                  fontWeight: 500,
                  color: '#111827',
                }}
              >
                {evt.label}
              </td>
              {CHANNELS.map((ch) => {
                const enabled = isEnabled(evt.key, ch.key);
                return (
                  <td key={ch.key} style={{ padding: '12px 16px', textAlign: 'center' }}>
                    <button
                      onClick={() => handleToggle(evt.key, ch.key)}
                      disabled={updateMutation.isPending}
                      style={{
                        width: '44px',
                        height: '24px',
                        borderRadius: '12px',
                        border: 'none',
                        backgroundColor: enabled ? '#3b82f6' : '#d1d5db',
                        cursor: updateMutation.isPending ? 'not-allowed' : 'pointer',
                        position: 'relative',
                        transition: 'background-color 0.2s',
                      }}
                      aria-label={`${evt.label} ${ch.label}: ${enabled ? 'enabled' : 'disabled'}`}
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
                          left: enabled ? '23px' : '3px',
                          transition: 'left 0.2s',
                          boxShadow: '0 1px 3px rgba(0,0,0,0.2)',
                        }}
                      />
                    </button>
                  </td>
                );
              })}
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
}
