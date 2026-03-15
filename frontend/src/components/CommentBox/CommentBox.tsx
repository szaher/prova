import { useState } from 'react';
import { useMutation, useQueryClient } from '@tanstack/react-query';
import { Input, Button, Typography } from 'antd';
import { commentsApi } from '../../services/api';
import type { CreateCommentRequest } from '../../types';

const { TextArea } = Input;
const { Text } = Typography;

const MAX_CHARS = 5000;

interface CommentBoxProps {
  experimentId: string;
  parentId?: string;
  onCancel?: () => void;
}

export function CommentBox({ experimentId, parentId, onCancel }: CommentBoxProps) {
  const [content, setContent] = useState('');
  const queryClient = useQueryClient();

  const isReply = !!parentId;

  const createMutation = useMutation({
    mutationFn: (data: CreateCommentRequest) => commentsApi.create(experimentId, data),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['comments', experimentId] });
      queryClient.invalidateQueries({ queryKey: ['history', experimentId] });
      setContent('');
      onCancel?.();
    },
  });

  const handleSubmit = () => {
    const trimmed = content.trim();
    if (!trimmed) return;
    createMutation.mutate({
      content: trimmed,
      ...(parentId ? { parent_id: parentId } : {}),
    });
  };

  const charCount = content.length;
  const isOverLimit = charCount > MAX_CHARS;

  return (
    <div style={{ marginBottom: isReply ? 0 : '16px' }}>
      <TextArea
        value={content}
        onChange={(e) => setContent(e.target.value)}
        placeholder={isReply ? 'Write a reply...' : 'Add a comment...'}
        autoSize={{ minRows: isReply ? 2 : 3, maxRows: 8 }}
        maxLength={MAX_CHARS}
        status={isOverLimit ? 'error' : undefined}
        style={{ fontSize: isReply ? '0.9rem' : '1rem' }}
      />
      <div
        style={{
          display: 'flex',
          justifyContent: 'space-between',
          alignItems: 'center',
          marginTop: '8px',
        }}
      >
        <Text
          type={isOverLimit ? 'danger' : 'secondary'}
          style={{ fontSize: '0.85rem' }}
        >
          {charCount} / {MAX_CHARS}
        </Text>
        <div style={{ display: 'flex', gap: '8px' }}>
          {isReply && onCancel && (
            <Button size={isReply ? 'small' : 'middle'} onClick={onCancel}>
              Cancel
            </Button>
          )}
          <Button
            type="primary"
            size={isReply ? 'small' : 'middle'}
            onClick={handleSubmit}
            loading={createMutation.isPending}
            disabled={!content.trim() || isOverLimit}
          >
            {isReply ? 'Reply' : 'Comment'}
          </Button>
        </div>
      </div>
      {createMutation.isError && (
        <Text type="danger" style={{ display: 'block', marginTop: '4px', fontSize: '0.85rem' }}>
          Failed to post comment. Please try again.
        </Text>
      )}
    </div>
  );
}
