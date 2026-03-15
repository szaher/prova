import { useState } from 'react';
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import { mvpApi } from '../../services/api';
import type { MVPFeatureItem, MVPPriority, CreateMVPItemRequest } from '../../types';

interface MVPDefinitionProps {
  experimentId: string;
  canEdit: boolean;
}

const PRIORITY_COLORS: Record<MVPPriority, string> = {
  must_have: '#dc2626',
  should_have: '#f97316',
  nice_to_have: '#3b82f6',
};

const PRIORITY_LABELS: Record<MVPPriority, string> = {
  must_have: 'Must Have',
  should_have: 'Should Have',
  nice_to_have: 'Nice to Have',
};

export function MVPDefinition({ experimentId, canEdit }: MVPDefinitionProps) {
  const queryClient = useQueryClient();
  const [showAddForm, setShowAddForm] = useState(false);

  // Form state
  const [formName, setFormName] = useState('');
  const [formDescription, setFormDescription] = useState('');
  const [formPriority, setFormPriority] = useState<MVPPriority>('must_have');
  const [formAcceptanceCriteria, setFormAcceptanceCriteria] = useState('');

  const { data, isLoading } = useQuery({
    queryKey: ['mvp-items', experimentId],
    queryFn: () => mvpApi.list(experimentId),
  });

  const createMutation = useMutation({
    mutationFn: (req: CreateMVPItemRequest) => mvpApi.create(experimentId, req),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['mvp-items', experimentId] });
      resetForm();
    },
  });

  const updateMutation = useMutation({
    mutationFn: ({ itemId, data: updateData }: { itemId: string; data: { is_completed?: boolean; is_in_scope?: boolean } }) =>
      mvpApi.update(experimentId, itemId, updateData),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['mvp-items', experimentId] });
    },
  });

  const deleteMutation = useMutation({
    mutationFn: (itemId: string) => mvpApi.remove(experimentId, itemId),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['mvp-items', experimentId] });
    },
  });

  const resetForm = () => {
    setFormName('');
    setFormDescription('');
    setFormPriority('must_have');
    setFormAcceptanceCriteria('');
    setShowAddForm(false);
  };

  const handleSubmit = (e: React.FormEvent) => {
    e.preventDefault();
    createMutation.mutate({
      name: formName,
      description: formDescription || undefined,
      priority: formPriority,
      acceptance_criteria: formAcceptanceCriteria || undefined,
      is_in_scope: true,
    });
  };

  if (isLoading) {
    return <div style={{ padding: '20px', color: '#666' }}>Loading MVP items...</div>;
  }

  const items = data?.items ?? [];
  const summary = data?.summary ?? {
    total: 0,
    must_have: 0,
    should_have: 0,
    nice_to_have: 0,
    completed: 0,
    out_of_scope: 0,
    completion_percentage: 0,
  };

  const inScopeItems = items.filter((item) => item.is_in_scope);
  const outOfScopeItems = items.filter((item) => !item.is_in_scope);

  return (
    <div>
      {/* Progress */}
      <div style={{ marginBottom: '20px' }}>
        <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: '8px' }}>
          <span style={{ fontSize: '0.875rem', fontWeight: 500, color: '#374151' }}>
            Completion: {summary.completed} / {summary.total - summary.out_of_scope} in-scope items
          </span>
          <span style={{ fontSize: '0.875rem', fontWeight: 600, color: '#3b82f6' }}>
            {summary.completion_percentage}%
          </span>
        </div>
        <div
          style={{
            width: '100%',
            height: '8px',
            backgroundColor: '#e5e7eb',
            borderRadius: '4px',
            overflow: 'hidden',
          }}
        >
          <div
            style={{
              width: `${summary.completion_percentage}%`,
              height: '100%',
              backgroundColor: summary.completion_percentage === 100 ? '#22c55e' : '#3b82f6',
              borderRadius: '4px',
              transition: 'width 0.3s',
            }}
          />
        </div>
        <div style={{ display: 'flex', gap: '16px', marginTop: '8px', fontSize: '0.8rem', color: '#6b7280' }}>
          <span>Must Have: {summary.must_have}</span>
          <span>Should Have: {summary.should_have}</span>
          <span>Nice to Have: {summary.nice_to_have}</span>
        </div>
      </div>

      {/* In-Scope Items */}
      {inScopeItems.length === 0 && !showAddForm ? (
        <div
          style={{
            padding: '30px',
            textAlign: 'center',
            color: '#6b7280',
            backgroundColor: '#f9fafb',
            borderRadius: '8px',
            border: '1px dashed #d1d5db',
          }}
        >
          <p style={{ margin: '0 0 10px' }}>No MVP items defined yet.</p>
          {canEdit && (
            <button
              onClick={() => setShowAddForm(true)}
              style={{
                padding: '8px 16px',
                backgroundColor: '#3b82f6',
                color: 'white',
                border: 'none',
                borderRadius: '6px',
                cursor: 'pointer',
                fontWeight: 500,
              }}
            >
              Add First Item
            </button>
          )}
        </div>
      ) : (
        <div>
          {inScopeItems.map((item) => (
            <MVPItemRow
              key={item.id}
              item={item}
              canEdit={canEdit}
              onToggleComplete={(id, completed) =>
                updateMutation.mutate({ itemId: id, data: { is_completed: completed } })
              }
              onMoveOutOfScope={(id) =>
                updateMutation.mutate({ itemId: id, data: { is_in_scope: false } })
              }
              onDelete={(id) => deleteMutation.mutate(id)}
              isPending={updateMutation.isPending || deleteMutation.isPending}
            />
          ))}
        </div>
      )}

      {/* Add Item Button */}
      {canEdit && inScopeItems.length > 0 && !showAddForm && (
        <button
          onClick={() => setShowAddForm(true)}
          style={{
            marginTop: '12px',
            padding: '8px 16px',
            backgroundColor: '#3b82f6',
            color: 'white',
            border: 'none',
            borderRadius: '6px',
            cursor: 'pointer',
            fontWeight: 500,
            fontSize: '0.875rem',
          }}
        >
          + Add Item
        </button>
      )}

      {/* Add Item Form */}
      {showAddForm && (
        <form
          onSubmit={handleSubmit}
          style={{
            marginTop: '16px',
            padding: '16px',
            backgroundColor: '#f9fafb',
            borderRadius: '8px',
            border: '1px solid #e5e7eb',
          }}
        >
          <h4 style={{ margin: '0 0 12px', fontSize: '1rem', fontWeight: 600 }}>Add MVP Item</h4>
          <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: '12px', marginBottom: '12px' }}>
            <div>
              <label style={{ display: 'block', fontSize: '0.875rem', fontWeight: 500, marginBottom: '4px' }}>
                Name *
              </label>
              <input
                type="text"
                value={formName}
                onChange={(e) => setFormName(e.target.value)}
                required
                style={{
                  width: '100%',
                  padding: '8px',
                  border: '1px solid #d1d5db',
                  borderRadius: '6px',
                  fontSize: '0.875rem',
                  boxSizing: 'border-box',
                }}
              />
            </div>
            <div>
              <label style={{ display: 'block', fontSize: '0.875rem', fontWeight: 500, marginBottom: '4px' }}>
                Priority *
              </label>
              <select
                value={formPriority}
                onChange={(e) => setFormPriority(e.target.value as MVPPriority)}
                style={{
                  width: '100%',
                  padding: '8px',
                  border: '1px solid #d1d5db',
                  borderRadius: '6px',
                  fontSize: '0.875rem',
                  backgroundColor: 'white',
                  boxSizing: 'border-box',
                }}
              >
                <option value="must_have">Must Have</option>
                <option value="should_have">Should Have</option>
                <option value="nice_to_have">Nice to Have</option>
              </select>
            </div>
          </div>
          <div style={{ marginBottom: '12px' }}>
            <label style={{ display: 'block', fontSize: '0.875rem', fontWeight: 500, marginBottom: '4px' }}>
              Description
            </label>
            <textarea
              value={formDescription}
              onChange={(e) => setFormDescription(e.target.value)}
              rows={2}
              style={{
                width: '100%',
                padding: '8px',
                border: '1px solid #d1d5db',
                borderRadius: '6px',
                fontSize: '0.875rem',
                resize: 'vertical',
                boxSizing: 'border-box',
              }}
            />
          </div>
          <div style={{ marginBottom: '12px' }}>
            <label style={{ display: 'block', fontSize: '0.875rem', fontWeight: 500, marginBottom: '4px' }}>
              Acceptance Criteria
            </label>
            <textarea
              value={formAcceptanceCriteria}
              onChange={(e) => setFormAcceptanceCriteria(e.target.value)}
              rows={2}
              style={{
                width: '100%',
                padding: '8px',
                border: '1px solid #d1d5db',
                borderRadius: '6px',
                fontSize: '0.875rem',
                resize: 'vertical',
                boxSizing: 'border-box',
              }}
            />
          </div>
          <div style={{ display: 'flex', gap: '8px' }}>
            <button
              type="submit"
              disabled={createMutation.isPending || !formName.trim()}
              style={{
                padding: '8px 16px',
                backgroundColor: '#3b82f6',
                color: 'white',
                border: 'none',
                borderRadius: '6px',
                cursor: 'pointer',
                fontWeight: 500,
                fontSize: '0.875rem',
              }}
            >
              {createMutation.isPending ? 'Adding...' : 'Add Item'}
            </button>
            <button
              type="button"
              onClick={resetForm}
              style={{
                padding: '8px 16px',
                backgroundColor: 'white',
                color: '#374151',
                border: '1px solid #d1d5db',
                borderRadius: '6px',
                cursor: 'pointer',
                fontSize: '0.875rem',
              }}
            >
              Cancel
            </button>
          </div>
        </form>
      )}

      {/* Out of Scope Section */}
      {outOfScopeItems.length > 0 && (
        <div style={{ marginTop: '24px' }}>
          <h4
            style={{
              fontSize: '0.95rem',
              fontWeight: 600,
              color: '#6b7280',
              marginBottom: '8px',
              borderBottom: '1px solid #e5e7eb',
              paddingBottom: '8px',
            }}
          >
            Out of Scope ({outOfScopeItems.length})
          </h4>
          {outOfScopeItems.map((item) => (
            <div
              key={item.id}
              style={{
                display: 'flex',
                justifyContent: 'space-between',
                alignItems: 'center',
                padding: '8px 12px',
                marginBottom: '4px',
                backgroundColor: '#f9fafb',
                borderRadius: '6px',
                opacity: 0.7,
              }}
            >
              <div style={{ display: 'flex', alignItems: 'center', gap: '8px' }}>
                <span style={{ textDecoration: 'line-through', color: '#6b7280', fontSize: '0.875rem' }}>
                  {item.name}
                </span>
                <span
                  style={{
                    padding: '2px 8px',
                    borderRadius: '4px',
                    fontSize: '0.75rem',
                    fontWeight: 600,
                    backgroundColor: PRIORITY_COLORS[item.priority] + '20',
                    color: PRIORITY_COLORS[item.priority],
                  }}
                >
                  {PRIORITY_LABELS[item.priority]}
                </span>
              </div>
              {canEdit && (
                <button
                  onClick={() => updateMutation.mutate({ itemId: item.id, data: { is_in_scope: true } })}
                  disabled={updateMutation.isPending}
                  style={{
                    padding: '4px 10px',
                    fontSize: '0.8rem',
                    backgroundColor: 'white',
                    border: '1px solid #d1d5db',
                    borderRadius: '4px',
                    cursor: 'pointer',
                    color: '#374151',
                  }}
                >
                  Move In Scope
                </button>
              )}
            </div>
          ))}
        </div>
      )}
    </div>
  );
}

// Sub-component for individual MVP item rows
function MVPItemRow({
  item,
  canEdit,
  onToggleComplete,
  onMoveOutOfScope,
  onDelete,
  isPending,
}: {
  item: MVPFeatureItem;
  canEdit: boolean;
  onToggleComplete: (id: string, completed: boolean) => void;
  onMoveOutOfScope: (id: string) => void;
  onDelete: (id: string) => void;
  isPending: boolean;
}) {
  const [expanded, setExpanded] = useState(false);

  return (
    <div
      style={{
        padding: '10px 12px',
        marginBottom: '4px',
        backgroundColor: item.is_completed ? '#f0fdf4' : 'white',
        borderRadius: '6px',
        border: '1px solid #e5e7eb',
      }}
    >
      <div style={{ display: 'flex', alignItems: 'center', gap: '10px' }}>
        {canEdit && (
          <input
            type="checkbox"
            checked={item.is_completed}
            onChange={() => onToggleComplete(item.id, !item.is_completed)}
            disabled={isPending}
            style={{ width: '18px', height: '18px', cursor: 'pointer', accentColor: '#22c55e' }}
          />
        )}
        {!canEdit && (
          <span style={{ width: '18px', textAlign: 'center', color: item.is_completed ? '#22c55e' : '#d1d5db' }}>
            {item.is_completed ? '\u2713' : '\u25CB'}
          </span>
        )}
        <span
          style={{
            flex: 1,
            fontSize: '0.875rem',
            fontWeight: 500,
            textDecoration: item.is_completed ? 'line-through' : 'none',
            color: item.is_completed ? '#6b7280' : '#111827',
            cursor: 'pointer',
          }}
          onClick={() => setExpanded(!expanded)}
        >
          {item.name}
        </span>
        <span
          style={{
            padding: '2px 8px',
            borderRadius: '4px',
            fontSize: '0.75rem',
            fontWeight: 600,
            backgroundColor: PRIORITY_COLORS[item.priority] + '20',
            color: PRIORITY_COLORS[item.priority],
          }}
        >
          {PRIORITY_LABELS[item.priority]}
        </span>
        {canEdit && (
          <div style={{ display: 'flex', gap: '4px' }}>
            <button
              onClick={() => onMoveOutOfScope(item.id)}
              disabled={isPending}
              title="Move out of scope"
              style={{
                padding: '2px 6px',
                fontSize: '0.75rem',
                backgroundColor: 'white',
                border: '1px solid #d1d5db',
                borderRadius: '4px',
                cursor: 'pointer',
                color: '#f97316',
              }}
            >
              Out
            </button>
            <button
              onClick={() => onDelete(item.id)}
              disabled={isPending}
              title="Delete item"
              style={{
                padding: '2px 6px',
                fontSize: '0.75rem',
                backgroundColor: 'white',
                border: '1px solid #fca5a5',
                borderRadius: '4px',
                cursor: 'pointer',
                color: '#dc2626',
              }}
            >
              Del
            </button>
          </div>
        )}
      </div>
      {expanded && (item.description || item.acceptance_criteria) && (
        <div style={{ marginTop: '8px', paddingLeft: '28px', fontSize: '0.85rem', color: '#4b5563' }}>
          {item.description && <p style={{ margin: '0 0 4px' }}>{item.description}</p>}
          {item.acceptance_criteria && (
            <p style={{ margin: 0, fontStyle: 'italic', color: '#6b7280' }}>
              Acceptance: {item.acceptance_criteria}
            </p>
          )}
        </div>
      )}
    </div>
  );
}
