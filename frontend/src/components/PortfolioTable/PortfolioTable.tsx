import type { ExperimentListItem, ExperimentStatus, ReviewState } from '../../types';

interface PortfolioTableProps {
  experiments: ExperimentListItem[];
  filters: {
    team?: string;
    status?: ExperimentStatus;
    review_state?: ReviewState;
  };
  onFilterChange: (filters: {
    team?: string;
    status?: ExperimentStatus;
    review_state?: ReviewState;
  }) => void;
  onSort: (field: string) => void;
  currentSort?: string;
  currentOrder?: 'asc' | 'desc';
  total: number;
  page: number;
  perPage: number;
  onPageChange: (page: number) => void;
}

const STATUS_COLORS: Record<ExperimentStatus, string> = {
  proposed: '#6b7280',
  active: '#3b82f6',
  paused: '#eab308',
  under_review: '#f97316',
  closed: '#22c55e',
};

const STATUS_LABELS: Record<ExperimentStatus, string> = {
  proposed: 'Proposed',
  active: 'Active',
  paused: 'Paused',
  under_review: 'Under Review',
  closed: 'Closed',
};

export function PortfolioTable({
  experiments,
  filters,
  onFilterChange,
  onSort,
  currentSort,
  currentOrder,
  total,
  page,
  perPage,
  onPageChange,
}: PortfolioTableProps) {
  const totalPages = Math.ceil(total / perPage);
  const startIndex = (page - 1) * perPage + 1;
  const endIndex = Math.min(page * perPage, total);

  const handleSortClick = (field: string) => {
    onSort(field);
  };

  const getSortIndicator = (field: string) => {
    if (currentSort !== field) return ' ↕';
    return currentOrder === 'asc' ? ' ↑' : ' ↓';
  };

  return (
    <div style={{ width: '100%' }}>
      {/* Filters */}
      <div
        style={{
          display: 'flex',
          gap: '1rem',
          marginBottom: '1.5rem',
          padding: '1rem',
          backgroundColor: '#f9fafb',
          borderRadius: '0.5rem',
          border: '1px solid #e5e7eb',
        }}
      >
        <div style={{ flex: 1 }}>
          <label
            htmlFor="team-filter"
            style={{ display: 'block', fontSize: '0.875rem', fontWeight: 500, marginBottom: '0.25rem' }}
          >
            Team
          </label>
          <input
            id="team-filter"
            type="text"
            value={filters.team || ''}
            onChange={(e) => onFilterChange({ ...filters, team: e.target.value || undefined })}
            placeholder="Filter by team..."
            style={{
              width: '100%',
              padding: '0.5rem',
              border: '1px solid #d1d5db',
              borderRadius: '0.375rem',
              fontSize: '0.875rem',
            }}
          />
        </div>

        <div style={{ flex: 1 }}>
          <label
            htmlFor="status-filter"
            style={{ display: 'block', fontSize: '0.875rem', fontWeight: 500, marginBottom: '0.25rem' }}
          >
            Status
          </label>
          <select
            id="status-filter"
            value={filters.status || ''}
            onChange={(e) =>
              onFilterChange({ ...filters, status: e.target.value ? (e.target.value as ExperimentStatus) : undefined })
            }
            style={{
              width: '100%',
              padding: '0.5rem',
              border: '1px solid #d1d5db',
              borderRadius: '0.375rem',
              fontSize: '0.875rem',
              backgroundColor: 'white',
            }}
          >
            <option value="">All statuses</option>
            <option value="proposed">Proposed</option>
            <option value="active">Active</option>
            <option value="paused">Paused</option>
            <option value="under_review">Under Review</option>
            <option value="closed">Closed</option>
          </select>
        </div>

        <div style={{ flex: 1 }}>
          <label
            htmlFor="review-state-filter"
            style={{ display: 'block', fontSize: '0.875rem', fontWeight: 500, marginBottom: '0.25rem' }}
          >
            Review State
          </label>
          <select
            id="review-state-filter"
            value={filters.review_state || ''}
            onChange={(e) =>
              onFilterChange({
                ...filters,
                review_state: e.target.value ? (e.target.value as ReviewState) : undefined,
              })
            }
            style={{
              width: '100%',
              padding: '0.5rem',
              border: '1px solid #d1d5db',
              borderRadius: '0.375rem',
              fontSize: '0.875rem',
              backgroundColor: 'white',
            }}
          >
            <option value="">All review states</option>
            <option value="draft">Draft</option>
            <option value="ready_for_review">Ready for Review</option>
            <option value="reviewed">Reviewed</option>
          </select>
        </div>
      </div>

      {/* Table */}
      <div style={{ overflowX: 'auto', border: '1px solid #e5e7eb', borderRadius: '0.5rem' }}>
        <table style={{ width: '100%', borderCollapse: 'collapse', backgroundColor: 'white' }}>
          <thead>
            <tr style={{ backgroundColor: '#f9fafb', borderBottom: '1px solid #e5e7eb' }}>
              <th
                onClick={() => handleSortClick('title')}
                style={{
                  padding: '0.75rem 1rem',
                  textAlign: 'left',
                  fontSize: '0.875rem',
                  fontWeight: 600,
                  color: '#374151',
                  cursor: 'pointer',
                  userSelect: 'none',
                }}
              >
                Title{getSortIndicator('title')}
              </th>
              <th
                onClick={() => handleSortClick('owner_name')}
                style={{
                  padding: '0.75rem 1rem',
                  textAlign: 'left',
                  fontSize: '0.875rem',
                  fontWeight: 600,
                  color: '#374151',
                  cursor: 'pointer',
                  userSelect: 'none',
                }}
              >
                Owner{getSortIndicator('owner_name')}
              </th>
              <th
                onClick={() => handleSortClick('team')}
                style={{
                  padding: '0.75rem 1rem',
                  textAlign: 'left',
                  fontSize: '0.875rem',
                  fontWeight: 600,
                  color: '#374151',
                  cursor: 'pointer',
                  userSelect: 'none',
                }}
              >
                Team{getSortIndicator('team')}
              </th>
              <th
                onClick={() => handleSortClick('status')}
                style={{
                  padding: '0.75rem 1rem',
                  textAlign: 'left',
                  fontSize: '0.875rem',
                  fontWeight: 600,
                  color: '#374151',
                  cursor: 'pointer',
                  userSelect: 'none',
                }}
              >
                Status{getSortIndicator('status')}
              </th>
              <th
                onClick={() => handleSortClick('composite_score')}
                style={{
                  padding: '0.75rem 1rem',
                  textAlign: 'left',
                  fontSize: '0.875rem',
                  fontWeight: 600,
                  color: '#374151',
                  cursor: 'pointer',
                  userSelect: 'none',
                }}
              >
                Score{getSortIndicator('composite_score')}
              </th>
              <th
                onClick={() => handleSortClick('total_spend')}
                style={{
                  padding: '0.75rem 1rem',
                  textAlign: 'left',
                  fontSize: '0.875rem',
                  fontWeight: 600,
                  color: '#374151',
                  cursor: 'pointer',
                  userSelect: 'none',
                }}
              >
                Spend{getSortIndicator('total_spend')}
              </th>
              <th
                style={{
                  padding: '0.75rem 1rem',
                  textAlign: 'left',
                  fontSize: '0.875rem',
                  fontWeight: 600,
                  color: '#374151',
                }}
              >
                Decision
              </th>
            </tr>
          </thead>
          <tbody>
            {experiments.length === 0 ? (
              <tr>
                <td
                  colSpan={7}
                  style={{
                    padding: '2rem',
                    textAlign: 'center',
                    color: '#6b7280',
                    fontSize: '0.875rem',
                  }}
                >
                  No experiments found
                </td>
              </tr>
            ) : (
              experiments.map((exp) => (
                <tr
                  key={exp.id}
                  onClick={() => window.location.href = `/experiments/${exp.id}`}
                  style={{
                    borderBottom: '1px solid #e5e7eb',
                    backgroundColor: exp.is_incomplete ? '#fef3c7' : 'white',
                    cursor: 'pointer',
                    transition: 'background-color 0.1s',
                  }}
                  onMouseEnter={(e) => { e.currentTarget.style.backgroundColor = '#f0f4ff'; }}
                  onMouseLeave={(e) => { e.currentTarget.style.backgroundColor = exp.is_incomplete ? '#fef3c7' : 'white'; }}
                >
                  <td style={{ padding: '0.75rem 1rem', fontSize: '0.875rem' }}>
                    <div style={{ display: 'flex', alignItems: 'center', gap: '0.5rem' }}>
                      <span style={{ color: '#2563eb', fontWeight: 500 }}>{exp.title}</span>
                      {exp.is_stale && (
                        <span
                          style={{
                            fontSize: '0.75rem',
                            backgroundColor: '#fee2e2',
                            color: '#991b1b',
                            padding: '0.125rem 0.375rem',
                            borderRadius: '0.25rem',
                            fontWeight: 500,
                          }}
                        >
                          STALE
                        </span>
                      )}
                    </div>
                  </td>
                  <td style={{ padding: '0.75rem 1rem', fontSize: '0.875rem' }}>{exp.owner_name}</td>
                  <td style={{ padding: '0.75rem 1rem', fontSize: '0.875rem' }}>{exp.team}</td>
                  <td style={{ padding: '0.75rem 1rem', fontSize: '0.875rem' }}>
                    <span
                      style={{
                        display: 'inline-block',
                        backgroundColor: STATUS_COLORS[exp.status],
                        color: 'white',
                        padding: '0.25rem 0.75rem',
                        borderRadius: '0.375rem',
                        fontSize: '0.75rem',
                        fontWeight: 600,
                        textTransform: 'uppercase',
                      }}
                    >
                      {STATUS_LABELS[exp.status]}
                    </span>
                  </td>
                  <td style={{ padding: '0.75rem 1rem', fontSize: '0.875rem' }}>
                    {exp.composite_score !== undefined && exp.composite_score !== null
                      ? exp.composite_score.toFixed(2)
                      : '—'}
                  </td>
                  <td style={{ padding: '0.75rem 1rem', fontSize: '0.875rem' }}>
                    ${(exp.total_spend ?? 0).toLocaleString()}
                  </td>
                  <td style={{ padding: '0.75rem 1rem', fontSize: '0.875rem' }}>
                    {exp.latest_decision ? (
                      <span style={{ textTransform: 'capitalize' }}>{exp.latest_decision.replace('_', ' ')}</span>
                    ) : (
                      '—'
                    )}
                  </td>
                </tr>
              ))
            )}
          </tbody>
        </table>
      </div>

      {/* Pagination */}
      <div
        style={{
          display: 'flex',
          justifyContent: 'space-between',
          alignItems: 'center',
          marginTop: '1rem',
          padding: '0.75rem 0',
        }}
      >
        <div style={{ fontSize: '0.875rem', color: '#6b7280' }}>
          Showing {experiments.length > 0 ? startIndex : 0} to {endIndex} of {total} experiments
        </div>
        <div style={{ display: 'flex', gap: '0.5rem' }}>
          <button
            onClick={() => onPageChange(page - 1)}
            disabled={page === 1}
            style={{
              padding: '0.5rem 1rem',
              border: '1px solid #d1d5db',
              borderRadius: '0.375rem',
              backgroundColor: page === 1 ? '#f9fafb' : 'white',
              color: page === 1 ? '#9ca3af' : '#374151',
              fontSize: '0.875rem',
              fontWeight: 500,
              cursor: page === 1 ? 'not-allowed' : 'pointer',
            }}
          >
            Previous
          </button>
          <span
            style={{
              padding: '0.5rem 1rem',
              fontSize: '0.875rem',
              color: '#374151',
              display: 'flex',
              alignItems: 'center',
            }}
          >
            Page {page} of {totalPages || 1}
          </span>
          <button
            onClick={() => onPageChange(page + 1)}
            disabled={page >= totalPages}
            style={{
              padding: '0.5rem 1rem',
              border: '1px solid #d1d5db',
              borderRadius: '0.375rem',
              backgroundColor: page >= totalPages ? '#f9fafb' : 'white',
              color: page >= totalPages ? '#9ca3af' : '#374151',
              fontSize: '0.875rem',
              fontWeight: 500,
              cursor: page >= totalPages ? 'not-allowed' : 'pointer',
            }}
          >
            Next
          </button>
        </div>
      </div>
    </div>
  );
}
