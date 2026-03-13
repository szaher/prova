import { useState } from 'react';
import { useMutation, useQueryClient } from '@tanstack/react-query';
import { decisionsApi } from '../../services/api';
import type { Decision, DecisionType, CreateDecisionRequest } from '../../types';

interface DecisionPanelProps {
  experimentId: string;
  decisions: Decision[];
  onDecisionRecorded?: (decision: Decision) => void;
  hasSuccessCriteriaMet?: boolean;
}

export function DecisionPanel({
  experimentId,
  decisions,
  onDecisionRecorded,
  hasSuccessCriteriaMet = false,
}: DecisionPanelProps) {
  const queryClient = useQueryClient();
  const [decisionType, setDecisionType] = useState<DecisionType>('continue');
  const [rationale, setRationale] = useState('');
  const [showWarning, setShowWarning] = useState(false);

  const createMutation = useMutation({
    mutationFn: (data: CreateDecisionRequest) => decisionsApi.create(experimentId, data),
    onSuccess: (newDecision) => {
      queryClient.invalidateQueries({ queryKey: ['experiment', experimentId] });
      onDecisionRecorded?.(newDecision);
      setRationale('');
      setShowWarning(false);
    },
  });

  const handleSubmit = (e: React.FormEvent) => {
    e.preventDefault();

    if (!rationale.trim()) {
      alert('Rationale is required');
      return;
    }

    // Show warning if recording standardize/productize without success criteria met
    if ((decisionType === 'standardize' || decisionType === 'productize') && !hasSuccessCriteriaMet) {
      if (!showWarning) {
        setShowWarning(true);
        return;
      }
    }

    createMutation.mutate({ decision_type: decisionType, rationale: rationale.trim() });
  };

  const handleDecisionTypeChange = (type: DecisionType) => {
    setDecisionType(type);
    setShowWarning(false);
  };

  const decisionOptions: { value: DecisionType; label: string; color: string }[] = [
    { value: 'stop', label: 'Stop', color: '#dc2626' },
    { value: 'continue', label: 'Continue', color: '#0066cc' },
    { value: 'standardize', label: 'Standardize', color: '#059669' },
    { value: 'productize', label: 'Productize', color: '#7c3aed' },
  ];

  return (
    <div style={{ border: '1px solid #ddd', borderRadius: '8px', padding: '20px', marginBottom: '20px' }}>
      <h3 style={{ marginTop: 0, marginBottom: '20px', fontSize: '1.25rem' }}>Record Decision</h3>

      <form onSubmit={handleSubmit}>
        <div style={{ marginBottom: '20px' }}>
          <label style={{ display: 'block', marginBottom: '10px', fontWeight: 'bold', fontSize: '0.9rem' }}>
            Decision Type
          </label>
          <div style={{ display: 'flex', gap: '10px', flexWrap: 'wrap' }}>
            {decisionOptions.map((option) => (
              <label
                key={option.value}
                style={{
                  display: 'flex',
                  alignItems: 'center',
                  padding: '8px 12px',
                  borderRadius: '6px',
                  border: `2px solid ${decisionType === option.value ? option.color : '#ddd'}`,
                  backgroundColor: decisionType === option.value ? `${option.color}15` : 'white',
                  cursor: 'pointer',
                  transition: 'all 0.2s',
                }}
              >
                <input
                  type="radio"
                  name="decisionType"
                  value={option.value}
                  checked={decisionType === option.value}
                  onChange={() => handleDecisionTypeChange(option.value)}
                  style={{ marginRight: '8px' }}
                />
                <span style={{ fontWeight: decisionType === option.value ? 'bold' : 'normal', color: option.color }}>
                  {option.label}
                </span>
              </label>
            ))}
          </div>
        </div>

        <div style={{ marginBottom: '20px' }}>
          <label htmlFor="rationale" style={{ display: 'block', marginBottom: '5px', fontWeight: 'bold', fontSize: '0.9rem' }}>
            Rationale <span style={{ color: '#dc2626' }}>*</span>
          </label>
          <textarea
            id="rationale"
            value={rationale}
            onChange={(e) => setRationale(e.target.value)}
            required
            rows={4}
            placeholder="Explain the reasoning behind this decision..."
            style={{
              width: '100%',
              padding: '10px',
              border: '1px solid #ddd',
              borderRadius: '6px',
              fontSize: '1rem',
              fontFamily: 'inherit',
              resize: 'vertical',
            }}
          />
        </div>

        {showWarning && (
          <div
            style={{
              padding: '15px',
              backgroundColor: '#fef3c7',
              border: '1px solid #f59e0b',
              borderRadius: '6px',
              marginBottom: '15px',
            }}
          >
            <strong style={{ color: '#92400e' }}>Warning:</strong>
            <p style={{ margin: '5px 0 0 0', color: '#92400e' }}>
              You are recording a {decisionType} decision without success criteria being met. Are you sure you want to
              proceed? Click Submit again to confirm.
            </p>
          </div>
        )}

        {createMutation.isError && (
          <div
            style={{
              padding: '10px',
              backgroundColor: '#fee',
              border: '1px solid #fcc',
              borderRadius: '4px',
              color: '#c00',
              marginBottom: '15px',
            }}
          >
            Failed to record decision. Please try again.
          </div>
        )}

        <button
          type="submit"
          disabled={createMutation.isPending}
          style={{
            backgroundColor: '#0066cc',
            color: 'white',
            border: 'none',
            borderRadius: '6px',
            padding: '10px 20px',
            fontSize: '1rem',
            cursor: createMutation.isPending ? 'not-allowed' : 'pointer',
            opacity: createMutation.isPending ? 0.6 : 1,
          }}
        >
          {createMutation.isPending ? 'Submitting...' : showWarning ? 'Confirm Submit' : 'Submit Decision'}
        </button>
      </form>

      {decisions.length > 0 && (
        <div style={{ marginTop: '30px' }}>
          <h4 style={{ fontSize: '1.1rem', marginBottom: '15px' }}>Decision History</h4>
          <div style={{ display: 'flex', flexDirection: 'column', gap: '15px' }}>
            {decisions.map((decision) => {
              const option = decisionOptions.find((opt) => opt.value === decision.decision_type);
              return (
                <div
                  key={decision.id}
                  style={{
                    padding: '15px',
                    border: `1px solid ${option?.color || '#ddd'}`,
                    borderLeft: `4px solid ${option?.color || '#ddd'}`,
                    borderRadius: '6px',
                    backgroundColor: '#fafafa',
                  }}
                >
                  <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: '8px' }}>
                    <span
                      style={{
                        fontWeight: 'bold',
                        color: option?.color || '#333',
                        textTransform: 'uppercase',
                        fontSize: '0.85rem',
                      }}
                    >
                      {decision.decision_type}
                    </span>
                    <span style={{ fontSize: '0.85rem', color: '#666' }}>
                      {new Date(decision.created_at).toLocaleDateString()}
                    </span>
                  </div>
                  <p style={{ margin: '0 0 8px 0', color: '#333' }}>{decision.rationale}</p>
                  <div style={{ fontSize: '0.85rem', color: '#666' }}>
                    Reviewer: <strong>{decision.reviewer_name}</strong>
                  </div>
                </div>
              );
            })}
          </div>
        </div>
      )}
    </div>
  );
}
