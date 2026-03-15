import { useState, useEffect } from 'react';
import { useMutation, useQueryClient } from '@tanstack/react-query';
import { Card, Button, Slider, Space, Typography, Progress, Alert } from 'antd';
import { SaveOutlined } from '@ant-design/icons';
import { scoringApi } from '../../services/api';
import { useAuth } from '../../hooks/useAuth';
import type { Score, UpsertScoreRequest } from '../../types';

const { Text } = Typography;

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

  const compositePercent = (parseFloat(compositeScore) / 5) * 100;

  const dimensionLabels: Record<keyof typeof dimensions, string> = {
    impact: 'Impact',
    feasibility: 'Feasibility',
    evidence_strength: 'Evidence Strength',
    strategic_alignment: 'Strategic Alignment',
    cost_efficiency: 'Cost Efficiency',
  };

  const marks = { 1: '1', 2: '2', 3: '3', 4: '4', 5: '5' };

  return (
    <Card title="Experiment Score" style={{ marginBottom: 20 }}>
      <Space direction="vertical" style={{ width: '100%' }} size="middle">
        {Object.entries(dimensionLabels).map(([key, label]) => (
          <div key={key}>
            <Text strong style={{ fontSize: 14 }}>
              {label}: {dimensions[key as keyof typeof dimensions]}
            </Text>
            <Slider
              min={1}
              max={5}
              step={1}
              marks={marks}
              value={dimensions[key as keyof typeof dimensions]}
              onChange={(value) => handleDimensionChange(key as keyof typeof dimensions, value)}
              disabled={isViewer}
            />
          </div>
        ))}

        <Card
          size="small"
          style={{ textAlign: 'center', backgroundColor: '#f0f9ff' }}
        >
          <Text type="secondary" style={{ display: 'block', marginBottom: 8 }}>
            Composite Score (UI Average)
          </Text>
          <Progress
            type="circle"
            percent={compositePercent}
            format={() => compositeScore}
            size={100}
            strokeColor="#1677ff"
          />
          {score && score.composite_score !== parseFloat(compositeScore) && (
            <Text type="secondary" style={{ display: 'block', marginTop: 8 }}>
              Server Weighted Score: {score.composite_score.toFixed(2)}
            </Text>
          )}
        </Card>

        {!isViewer && (
          <Button
            type="primary"
            icon={<SaveOutlined />}
            onClick={handleSave}
            loading={saveMutation.isPending}
          >
            Save Score
          </Button>
        )}

        {saveMutation.isError && (
          <Alert
            message="Failed to save score. Please try again."
            type="error"
            showIcon
          />
        )}

        {saveMutation.isSuccess && (
          <Alert
            message="Score saved successfully!"
            type="success"
            showIcon
          />
        )}

        {isViewer && (
          <Text type="secondary" italic>
            You have read-only access to scores.
          </Text>
        )}
      </Space>
    </Card>
  );
}
