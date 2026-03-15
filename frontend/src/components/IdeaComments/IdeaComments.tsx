import React, { useState } from 'react';
import { Button, Input, Space, Typography, Card, Popconfirm, Empty, Spin } from 'antd';
import { DeleteOutlined, MessageOutlined } from '@ant-design/icons';
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import { ideasApi } from '../../services/api';
import { useAuth } from '../../hooks/useAuth';
import type { IdeaComment } from '../../types';

const { TextArea } = Input;
const { Text } = Typography;

interface IdeaCommentsProps {
  ideaId: string;
}

export const IdeaComments: React.FC<IdeaCommentsProps> = ({ ideaId }) => {
  const queryClient = useQueryClient();
  const { user } = useAuth();

  const [newCommentContent, setNewCommentContent] = useState('');
  const [replyingTo, setReplyingTo] = useState<string | null>(null);
  const [replyContent, setReplyContent] = useState('');

  const { data, isLoading } = useQuery({
    queryKey: ['ideaComments', ideaId],
    queryFn: () => ideasApi.listComments(ideaId),
  });

  const createCommentMutation = useMutation({
    mutationFn: (content: string) => ideasApi.createComment(ideaId, { content }),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['ideaComments', ideaId] });
      queryClient.invalidateQueries({ queryKey: ['idea', ideaId] });
      setNewCommentContent('');
    },
  });

  const createReplyMutation = useMutation({
    mutationFn: ({ parentId, content }: { parentId: string; content: string }) =>
      ideasApi.createComment(ideaId, { content, parent_id: parentId }),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['ideaComments', ideaId] });
      queryClient.invalidateQueries({ queryKey: ['idea', ideaId] });
      setReplyingTo(null);
      setReplyContent('');
    },
  });

  const deleteCommentMutation = useMutation({
    mutationFn: (commentId: string) => ideasApi.deleteComment(ideaId, commentId),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['ideaComments', ideaId] });
      queryClient.invalidateQueries({ queryKey: ['idea', ideaId] });
    },
  });

  const handleSubmitComment = () => {
    if (!newCommentContent.trim()) return;
    createCommentMutation.mutate(newCommentContent);
  };

  const handleSubmitReply = (parentId: string) => {
    if (!replyContent.trim()) return;
    createReplyMutation.mutate({ parentId, content: replyContent });
  };

  const handleReplyClick = (commentId: string) => {
    setReplyingTo(commentId);
    setReplyContent('');
  };

  const handleCancelReply = () => {
    setReplyingTo(null);
    setReplyContent('');
  };

  const renderComment = (comment: IdeaComment, isNested = false) => {
    const isOwner = user?.subject_id === comment.author_id;
    const canDelete = isOwner && !comment.is_deleted;

    return (
      <div key={comment.id} style={{ marginBottom: isNested ? 8 : 16 }}>
        <Card
          size="small"
          style={{
            backgroundColor: comment.is_deleted ? '#f5f5f5' : isNested ? '#fafafa' : '#fff',
          }}
        >
          <Space direction="vertical" size="small" style={{ width: '100%' }}>
            <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
              <Space>
                <Text strong>{comment.author_name || 'Unknown'}</Text>
                <Text type="secondary" style={{ fontSize: '0.85rem' }}>
                  {new Date(comment.created_at).toLocaleString()}
                </Text>
              </Space>
              {canDelete && (
                <Popconfirm
                  title="Delete comment?"
                  onConfirm={() => deleteCommentMutation.mutate(comment.id)}
                  okText="Delete"
                  cancelText="Cancel"
                >
                  <Button
                    danger
                    size="small"
                    icon={<DeleteOutlined />}
                    loading={deleteCommentMutation.isPending}
                  />
                </Popconfirm>
              )}
            </div>

            {comment.is_deleted ? (
              <Text type="secondary" italic>[Comment deleted]</Text>
            ) : (
              <>
                <Text style={{ whiteSpace: 'pre-wrap' }}>{comment.content}</Text>
                {!isNested && (
                  <Button
                    size="small"
                    icon={<MessageOutlined />}
                    onClick={() => handleReplyClick(comment.id)}
                  >
                    Reply
                  </Button>
                )}
              </>
            )}
          </Space>

          {!isNested && replyingTo === comment.id && (
            <div style={{ marginTop: 12 }}>
              <TextArea
                value={replyContent}
                onChange={(e) => setReplyContent(e.target.value)}
                rows={3}
                placeholder="Write your reply..."
                disabled={createReplyMutation.isPending}
              />
              <Space style={{ marginTop: 8 }}>
                <Button
                  type="primary"
                  size="small"
                  onClick={() => handleSubmitReply(comment.id)}
                  disabled={!replyContent.trim()}
                  loading={createReplyMutation.isPending}
                >
                  Submit Reply
                </Button>
                <Button size="small" onClick={handleCancelReply}>
                  Cancel
                </Button>
              </Space>
            </div>
          )}
        </Card>

        {!isNested && comment.replies && comment.replies.length > 0 && (
          <div style={{ marginLeft: 32, marginTop: 8 }}>
            {comment.replies.map((reply) => renderComment(reply, true))}
          </div>
        )}
      </div>
    );
  };

  const comments = data?.comments || [];
  const topLevelComments = comments.filter((c) => !c.parent_id);

  return (
    <Card title="Comments">
      <Space direction="vertical" size="large" style={{ width: '100%' }}>
        <div>
          <TextArea
            value={newCommentContent}
            onChange={(e) => setNewCommentContent(e.target.value)}
            rows={3}
            placeholder="Share your thoughts..."
            disabled={createCommentMutation.isPending}
          />
          <Button
            type="primary"
            onClick={handleSubmitComment}
            disabled={!newCommentContent.trim()}
            loading={createCommentMutation.isPending}
            style={{ marginTop: 8 }}
          >
            Post Comment
          </Button>
        </div>

        {isLoading ? (
          <div style={{ textAlign: 'center', padding: '40px 0' }}>
            <Spin />
          </div>
        ) : topLevelComments.length === 0 ? (
          <Empty description="No comments yet. Be the first to comment!" />
        ) : (
          <div>
            {topLevelComments.map((comment) => renderComment(comment))}
          </div>
        )}
      </Space>
    </Card>
  );
};
