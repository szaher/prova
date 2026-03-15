import React, { useState } from 'react';
import { Modal, Button, Select, Form, Input, Space, Typography, Divider } from 'antd';
import { useMutation, useQueryClient } from '@tanstack/react-query';
import { ideasApi } from '../../services/api';
import type { Idea, PipelineStage } from '../../types';

const { TextArea } = Input;
const { Text } = Typography;

interface StageTransitionProps {
  idea: Idea;
  visible: boolean;
  onClose: () => void;
  onSuccess?: () => void;
  userRole: string;
}

const NEXT_STAGE: Record<PipelineStage, PipelineStage | null> = {
  p1_ideation: 'p2_hypothesis',
  p2_hypothesis: 'p3_mvp',
  p3_mvp: 'p4_productization',
  p4_productization: null,
};

const STAGE_LABELS: Record<PipelineStage, string> = {
  p1_ideation: 'P1: Ideation',
  p2_hypothesis: 'P2: Hypothesis',
  p3_mvp: 'P3: MVP',
  p4_productization: 'P4: Productization',
};

export const StageTransition: React.FC<StageTransitionProps> = ({
  idea,
  visible,
  onClose,
  onSuccess,
  userRole,
}) => {
  const queryClient = useQueryClient();
  const [advanceRationale, setAdvanceRationale] = useState('');
  const [regressTarget, setRegressTarget] = useState<PipelineStage | undefined>();
  const [regressRationale, setRegressRationale] = useState('');
  const [fastTrackTarget, setFastTrackTarget] = useState<PipelineStage | undefined>();
  const [fastTrackRationale, setFastTrackRationale] = useState('');

  const nextStage = NEXT_STAGE[idea.pipeline_stage];
  const isAdmin = userRole === 'admin';

  const advanceMutation = useMutation({
    mutationFn: () => ideasApi.advanceStage(idea.id, { rationale: advanceRationale }),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['ideas'] });
      queryClient.invalidateQueries({ queryKey: ['idea', idea.id] });
      queryClient.invalidateQueries({ queryKey: ['pipelineSummary'] });
      setAdvanceRationale('');
      onSuccess?.();
      onClose();
    },
  });

  const regressMutation = useMutation({
    mutationFn: () => ideasApi.regressStage(idea.id, {
      target_stage: regressTarget!,
      rationale: regressRationale,
    }),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['ideas'] });
      queryClient.invalidateQueries({ queryKey: ['idea', idea.id] });
      queryClient.invalidateQueries({ queryKey: ['pipelineSummary'] });
      setRegressTarget(undefined);
      setRegressRationale('');
      onSuccess?.();
      onClose();
    },
  });

  const fastTrackMutation = useMutation({
    mutationFn: () => ideasApi.fastTrack(idea.id, {
      target_stage: fastTrackTarget!,
      rationale: fastTrackRationale,
    }),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['ideas'] });
      queryClient.invalidateQueries({ queryKey: ['idea', idea.id] });
      queryClient.invalidateQueries({ queryKey: ['pipelineSummary'] });
      setFastTrackTarget(undefined);
      setFastTrackRationale('');
      onSuccess?.();
      onClose();
    },
  });

  const handleAdvance = () => {
    if (!advanceRationale.trim()) return;
    advanceMutation.mutate();
  };

  const handleRegress = () => {
    if (!regressTarget || !regressRationale.trim()) return;
    regressMutation.mutate();
  };

  const handleFastTrack = () => {
    if (!fastTrackTarget || !fastTrackRationale.trim()) return;
    fastTrackMutation.mutate();
  };

  const getPreviousStageOptions = (): PipelineStage[] => {
    const stages: PipelineStage[] = ['p1_ideation', 'p2_hypothesis', 'p3_mvp', 'p4_productization'];
    const currentIndex = stages.indexOf(idea.pipeline_stage);
    return stages.slice(0, currentIndex);
  };

  const getFastTrackOptions = (): PipelineStage[] => {
    const stages: PipelineStage[] = ['p2_hypothesis', 'p3_mvp', 'p4_productization'];
    const currentIndex = stages.indexOf(idea.pipeline_stage);
    return stages.slice(currentIndex + 2); // Skip next immediate stage
  };

  const isLoading = advanceMutation.isPending || regressMutation.isPending || fastTrackMutation.isPending;

  return (
    <Modal
      title="Manage Stage Transition"
      open={visible}
      onCancel={onClose}
      footer={null}
      width={600}
    >
      <Space direction="vertical" size="large" style={{ width: '100%' }}>
        <div>
          <Text strong>Current Stage: </Text>
          <Text>{STAGE_LABELS[idea.pipeline_stage]}</Text>
        </div>

        {nextStage && (
          <>
            <Divider />
            <div>
              <Text strong style={{ fontSize: '1rem', marginBottom: 8, display: 'block' }}>
                Advance to Next Stage
              </Text>
              <Form layout="vertical">
                <Form.Item label="Rationale" required>
                  <TextArea
                    value={advanceRationale}
                    onChange={(e) => setAdvanceRationale(e.target.value)}
                    rows={3}
                    placeholder="Explain why this idea should advance to the next stage"
                    disabled={isLoading}
                  />
                </Form.Item>
                <Button
                  type="primary"
                  onClick={handleAdvance}
                  disabled={!advanceRationale.trim()}
                  loading={advanceMutation.isPending}
                >
                  Advance to {STAGE_LABELS[nextStage]}
                </Button>
              </Form>
            </div>
          </>
        )}

        {getPreviousStageOptions().length > 0 && (
          <>
            <Divider />
            <div>
              <Text strong style={{ fontSize: '1rem', marginBottom: 8, display: 'block' }}>
                Return to Previous Stage
              </Text>
              <Form layout="vertical">
                <Form.Item label="Target Stage" required>
                  <Select
                    value={regressTarget}
                    onChange={setRegressTarget}
                    placeholder="Select target stage"
                    disabled={isLoading}
                    options={getPreviousStageOptions().map((stage) => ({
                      value: stage,
                      label: STAGE_LABELS[stage],
                    }))}
                  />
                </Form.Item>
                <Form.Item label="Rationale" required>
                  <TextArea
                    value={regressRationale}
                    onChange={(e) => setRegressRationale(e.target.value)}
                    rows={3}
                    placeholder="Explain why this idea should return to a previous stage"
                    disabled={isLoading}
                  />
                </Form.Item>
                <Button
                  onClick={handleRegress}
                  disabled={!regressTarget || !regressRationale.trim()}
                  loading={regressMutation.isPending}
                >
                  Return to Selected Stage
                </Button>
              </Form>
            </div>
          </>
        )}

        {isAdmin && getFastTrackOptions().length > 0 && (
          <>
            <Divider />
            <div>
              <Text strong style={{ fontSize: '1rem', marginBottom: 8, display: 'block', color: '#ff4d4f' }}>
                Fast-Track (Admin Only)
              </Text>
              <Form layout="vertical">
                <Form.Item label="Target Stage" required>
                  <Select
                    value={fastTrackTarget}
                    onChange={setFastTrackTarget}
                    placeholder="Select target stage"
                    disabled={isLoading}
                    options={getFastTrackOptions().map((stage) => ({
                      value: stage,
                      label: STAGE_LABELS[stage],
                    }))}
                  />
                </Form.Item>
                <Form.Item label="Rationale" required>
                  <TextArea
                    value={fastTrackRationale}
                    onChange={(e) => setFastTrackRationale(e.target.value)}
                    rows={3}
                    placeholder="Explain why this idea should be fast-tracked"
                    disabled={isLoading}
                  />
                </Form.Item>
                <Button
                  danger
                  onClick={handleFastTrack}
                  disabled={!fastTrackTarget || !fastTrackRationale.trim()}
                  loading={fastTrackMutation.isPending}
                >
                  Fast-Track to Selected Stage
                </Button>
              </Form>
            </div>
          </>
        )}
      </Space>
    </Modal>
  );
};
