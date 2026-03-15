import React from 'react';
import { Card, Tag, Space, Typography, Button } from 'antd';
import { LikeOutlined, LikeFilled, CrownOutlined } from '@ant-design/icons';
import { useNavigate } from 'react-router-dom';
import { useMutation, useQueryClient } from '@tanstack/react-query';
import { ideasApi } from '../../services/api';
import type { Idea, PipelineStage } from '../../types';

const { Text, Paragraph } = Typography;

interface IdeaCardProps {
  idea: Idea;
}

const STAGE_COLORS: Record<PipelineStage, string> = {
  p1_ideation: 'blue',
  p2_hypothesis: 'orange',
  p3_mvp: 'green',
  p4_productization: 'purple',
};

const STAGE_LABELS: Record<PipelineStage, string> = {
  p1_ideation: 'P1: Ideation',
  p2_hypothesis: 'P2: Hypothesis',
  p3_mvp: 'P3: MVP',
  p4_productization: 'P4: Productization',
};

export const IdeaCard: React.FC<IdeaCardProps> = ({ idea }) => {
  const navigate = useNavigate();
  const queryClient = useQueryClient();

  const toggleVoteMutation = useMutation({
    mutationFn: () => ideasApi.toggleVote(idea.id),
    onMutate: async () => {
      // Optimistic update
      await queryClient.cancelQueries({ queryKey: ['ideas'] });
      const previousData = queryClient.getQueryData(['ideas']);

      queryClient.setQueryData(['ideas'], (old: any) => {
        if (!old) return old;
        return {
          ...old,
          ideas: old.ideas.map((i: Idea) =>
            i.id === idea.id
              ? {
                  ...i,
                  has_voted: !i.has_voted,
                  vote_count: i.has_voted ? i.vote_count - 1 : i.vote_count + 1,
                }
              : i
          ),
        };
      });

      return { previousData };
    },
    onError: (_err, _variables, context) => {
      // Rollback on error
      if (context?.previousData) {
        queryClient.setQueryData(['ideas'], context.previousData);
      }
    },
    onSettled: () => {
      queryClient.invalidateQueries({ queryKey: ['ideas'] });
      queryClient.invalidateQueries({ queryKey: ['idea', idea.id] });
    },
  });

  const handleVoteClick = (e: React.MouseEvent) => {
    e.stopPropagation();
    toggleVoteMutation.mutate();
  };

  const handleCardClick = () => {
    navigate(`/ideas/${idea.id}`);
  };

  const truncateDescription = (text: string, maxLength: number = 200) => {
    if (text.length <= maxLength) return text;
    return text.substring(0, maxLength) + '...';
  };

  return (
    <Card
      hoverable
      onClick={handleCardClick}
      style={{ marginBottom: 16 }}
      size="small"
    >
      <Space direction="vertical" size="small" style={{ width: '100%' }}>
        <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'flex-start' }}>
          <Text strong style={{ fontSize: '1.1rem' }}>{idea.title}</Text>
          {idea.is_leadership_sponsored && (
            <Tag icon={<CrownOutlined />} color="gold">Leadership Sponsored</Tag>
          )}
        </div>

        <Paragraph
          style={{ marginBottom: 8, color: '#666' }}
          ellipsis={{ rows: 3, expandable: false }}
        >
          {truncateDescription(idea.problem_description)}
        </Paragraph>

        <Space wrap>
          {idea.category_name && (
            <Tag color="default">{idea.category_name}</Tag>
          )}
          <Tag color={STAGE_COLORS[idea.pipeline_stage]}>
            {STAGE_LABELS[idea.pipeline_stage]}
          </Tag>
        </Space>

        <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginTop: 8 }}>
          <Space size="large">
            <Text type="secondary" style={{ fontSize: '0.85rem' }}>
              By {idea.submitter_name || 'Unknown'}
            </Text>
            <Text type="secondary" style={{ fontSize: '0.85rem' }}>
              {new Date(idea.created_at).toLocaleDateString()}
            </Text>
          </Space>

          <Button
            type={idea.has_voted ? 'primary' : 'default'}
            icon={idea.has_voted ? <LikeFilled /> : <LikeOutlined />}
            onClick={handleVoteClick}
            loading={toggleVoteMutation.isPending}
            size="small"
          >
            {idea.vote_count}
          </Button>
        </div>
      </Space>
    </Card>
  );
};
