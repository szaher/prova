import { useState, useEffect } from 'react';
import { useMutation, useQueryClient } from '@tanstack/react-query';
import { scoringApi } from '../../services/api';
import { useAuth } from '../../hooks/useAuth';
import type { Score, UpsertScoreRequest } from '../../types';

interface ScoreCardProps {
  experimentId: string;
  score: Score | null;
  onScoreSaved?: (score: Score) => void;
}

export function ScoreCard({ experimentId, score, onScoreSaved }: ScoreCardProps) {
  const { hasRole } = useAuth();
  const queryClient = useQueryClient();
  const isViewer = !hasRole('editor');

  const [dimensions, setDimensions] = useState({
    impact: score?.impact ?? 3,
    feasibility: score?.feasibility ?? 3,
    evidence_strength: score?.evidence_strength ?? 3,
    strategic_alignment: score?.strategic_alignment ?? 3,
    cost_efficiency: score?.cost_efficiency ?? 3,
  });

  useEffect(() => {
    if (score) {
      setDimensions({
        impact: score.impact,
        feasibility: score.feasibility,
        evidence_strength: score.evidence_strength,
        strategic_alignment: score.strategic_alignment,
        cost_efficiency: score.cost_efficiency,
      });
    }
  }, [score]);

  const saveMutation = useMutation({
    mutationFn: (data: UpsertScoreRequest) => scoringApi.upsert(experimentId, data),
    onSuccess: (newScore) => {
      queryClient.invalidateQueries({ queryKey: ['experiment', experimentId] });
      onScoreSaved?.(newScore);
    },
  });

  const handleSave = () => {
    saveMutation.mutate(dimensions);
  };

  const handleDimensionChange = (dimension: keyof typeof dimensions, value: number) => {
    setDimensions((prev) => ({ ...prev, [dimension]: value }));
  };

  // Simple average for UI display (server computes weighted score)
  const compositeScore = (
    (dimensions.impact +
      dimensions.feasibility +
      dimensions.evidence_strength +
      dimensions.strategic_alignment +
      dimensions.cost_efficiency) /
    5
  ).toFixed(2);

  const dimensionLabels = {
    impact: 'Impact',
    feasibility: 'Feasibility',
    evidence_strength: 'Evidence Strength',
    strategic_alignment: 'Strategic Alignment',
    cost_efficiency: 'Cost Efficiency',
  };

  return (
    <div style={{ border: '1px solid #ddd', borderRadius: '8px', padding: '20px', marginBottom: '20px' }}>
      <h3 style={{ marginTop: 0, marginBottom: '20px', fontSize: '1.25rem' }}>Experiment Score</h3>

      <div style={{ marginBottom: '20px' }}>
        {Object.entries(dimensionLabels).map(([key, label]) => (
          <div key={key} style={{ marginBottom: '15px' }}>
            <label
              htmlFor={`score-${key}`}
              style={{ display: 'block', marginBottom: '5px', fontWeight: 'bold', fontSize: '0.9rem' }}
            >
              {label}: {dimensions[key as keyof typeof dimensions]}
            </label>
            <div style={{ display: 'flex', alignItems: 'center', gap: '10px' }}>
              <span style={{ fontSize: '0.85rem', color: '#666' }}>1</span>
              <input
                id={`score-${key}`}
                type="range"
                min="1"
                max="5"
                step="1"
                value={dimensions[key as keyof typeof dimensions]}
                onChange={(e) => handleDimensionChange(key as keyof typeof dimensions, Number(e.target.value))}
                disabled={isViewer}
                style={{ flex: 1 }}
              />
              <span style={{ fontSize: '0.85rem', color: '#666' }}>5</span>
            </div>
          </div>
        ))}
      </div>

      <div
        style={{
          backgroundColor: '#f0f9ff',
          padding: '15px',
          borderRadius: '6px',
          marginBottom: '15px',
          textAlign: 'center',
        }}
      >
        <div style={{ fontSize: '0.9rem', color: '#666', marginBottom: '5px' }}>Composite Score (UI Average)</div>
        <div style={{ fontSize: '2rem', fontWeight: 'bold', color: '#0066cc' }}>{compositeScore}</div>
        {score && score.composite_score !== parseFloat(compositeScore) && (
          <div style={{ fontSize: '0.85rem', color: '#666', marginTop: '5px' }}>
            Server Weighted Score: {score.composite_score.toFixed(2)}
          </div>
        )}
      </div>

      {!isViewer && (
        <button
          onClick={handleSave}
          disabled={saveMutation.isPending}
          style={{
            backgroundColor: '#0066cc',
            color: 'white',
            border: 'none',
            borderRadius: '6px',
            padding: '10px 20px',
            fontSize: '1rem',
            cursor: saveMutation.isPending ? 'not-allowed' : 'pointer',
            opacity: saveMutation.isPending ? 0.6 : 1,
          }}
        >
          {saveMutation.isPending ? 'Saving...' : 'Save Score'}
        </button>
      )}

      {saveMutation.isError && (
        <div style={{ marginTop: '10px', padding: '10px', backgroundColor: '#fee', borderRadius: '4px', color: '#c00' }}>
          Failed to save score. Please try again.
        </div>
      )}

      {saveMutation.isSuccess && (
        <div style={{ marginTop: '10px', padding: '10px', backgroundColor: '#efe', borderRadius: '4px', color: '#060' }}>
          Score saved successfully!
        </div>
      )}

      {isViewer && (
        <div style={{ fontSize: '0.9rem', color: '#666', fontStyle: 'italic' }}>
          You have read-only access to scores.
        </div>
      )}
    </div>
  );
}
