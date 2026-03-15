import { useState } from 'react';
import { useQuery } from '@tanstack/react-query';
import { Timeline, Card, Tag, Avatar, Segmented, Pagination, Typography, Button } from 'antd';
import {
  HistoryOutlined,
  SwapOutlined,
  UserSwitchOutlined,
  CheckCircleOutlined,
  LineChartOutlined,
  DollarOutlined,
  PaperClipOutlined,
  ApiOutlined,
  UndoOutlined,
  CommentOutlined,
  MessageOutlined,
  AppstoreAddOutlined,
  CheckSquareOutlined,
} from '@ant-design/icons';
import { commentsApi, historyApi } from '../../services/api';
import { CommentBox } from '../CommentBox';
import type { Comment, HistoryEntry, HistoryEntryType } from '../../types';

const { Text } = Typography;

type FilterType = 'All' | 'Comments' | 'System Events';

interface ActivityFeedProps {
  experimentId: string;
}

interface TimelineItem {
  kind: 'comment' | 'history';
  date: string;
  comment?: Comment;
  history?: HistoryEntry;
}

const ENTRY_TYPE_CONFIG: Record<HistoryEntryType, { label: string; color: string; icon: React.ReactNode }> = {
  status_change:     { label: 'Status Changed',       color: '#0066cc', icon: <SwapOutlined /> },
  owner_change:      { label: 'Owner Changed',        color: '#7c3aed', icon: <UserSwitchOutlined /> },
  decision:          { label: 'Decision Recorded',    color: '#059669', icon: <CheckCircleOutlined /> },
  metric_update:     { label: 'Metric Updated',       color: '#f59e0b', icon: <LineChartOutlined /> },
  spend_added:       { label: 'Spend Added',          color: '#dc2626', icon: <DollarOutlined /> },
  artifact_added:    { label: 'Artifact Added',       color: '#06b6d4', icon: <PaperClipOutlined /> },
  webhook_update:    { label: 'Webhook Update',       color: '#8b5cf6', icon: <ApiOutlined /> },
  reopen:            { label: 'Experiment Reopened',   color: '#ef4444', icon: <UndoOutlined /> },
  comment:           { label: 'Comment Added',        color: '#2563eb', icon: <CommentOutlined /> },
  comment_reply:     { label: 'Reply Added',          color: '#2563eb', icon: <MessageOutlined /> },
  mvp_item_added:    { label: 'MVP Item Added',       color: '#10b981', icon: <AppstoreAddOutlined /> },
  mvp_item_completed:{ label: 'MVP Item Completed',   color: '#059669', icon: <CheckSquareOutlined /> },
};

function CommentItem({ comment, experimentId, depth = 0 }: { comment: Comment; experimentId: string; depth?: number }) {
  const [showReplyBox, setShowReplyBox] = useState(false);

  if (comment.is_deleted) {
    return (
      <div style={{ marginLeft: depth * 24, marginBottom: '8px' }}>
        <Text type="secondary" italic>[This comment has been deleted]</Text>
      </div>
    );
  }

  return (
    <div style={{ marginLeft: depth * 24, marginBottom: '12px' }}>
      <div style={{ display: 'flex', alignItems: 'flex-start', gap: '10px' }}>
        <Avatar size={depth > 0 ? 'small' : 'default'} style={{ backgroundColor: '#1677ff', flexShrink: 0 }}>
          {comment.author_name.charAt(0).toUpperCase()}
        </Avatar>
        <div style={{ flex: 1 }}>
          <div style={{ display: 'flex', alignItems: 'center', gap: '8px', marginBottom: '4px' }}>
            <Text strong style={{ fontSize: depth > 0 ? '0.85rem' : '0.9rem' }}>
              {comment.author_name}
            </Text>
            <Text type="secondary" style={{ fontSize: '0.8rem' }}>
              {new Date(comment.created_at).toLocaleString()}
            </Text>
          </div>
          <div style={{ fontSize: depth > 0 ? '0.85rem' : '0.9rem', whiteSpace: 'pre-wrap', lineHeight: 1.5 }}>
            {comment.content}
          </div>
          <Button
            type="link"
            size="small"
            onClick={() => setShowReplyBox(!showReplyBox)}
            style={{ padding: 0, fontSize: '0.8rem', marginTop: '4px' }}
          >
            {showReplyBox ? 'Cancel' : 'Reply'}
          </Button>
          {showReplyBox && (
            <div style={{ marginTop: '8px' }}>
              <CommentBox
                experimentId={experimentId}
                parentId={comment.id}
                onCancel={() => setShowReplyBox(false)}
              />
            </div>
          )}
        </div>
      </div>
      {comment.replies && comment.replies.length > 0 && (
        <div style={{ marginTop: '8px' }}>
          {comment.replies.map((reply) => (
            <CommentItem
              key={reply.id}
              comment={reply}
              experimentId={experimentId}
              depth={depth + 1}
            />
          ))}
        </div>
      )}
    </div>
  );
}

function formatEntryValue(value: unknown): string {
  if (value == null) return '';
  if (typeof value === 'string') return value;
  if (typeof value === 'number' || typeof value === 'boolean') return String(value);
  if (typeof value === 'object') {
    const obj = value as Record<string, unknown>;
    // Status change: {from, to}
    if ('from' in obj && 'to' in obj) return `${obj.from} → ${obj.to}`;
    // Generic key-value
    return Object.entries(obj)
      .filter(([, v]) => v != null)
      .map(([k, v]) => `${k}: ${v}`)
      .join(', ');
  }
  return JSON.stringify(value);
}

function HistoryItem({ entry }: { entry: HistoryEntry }) {
  const config = ENTRY_TYPE_CONFIG[entry.entry_type] || {
    label: entry.entry_type,
    color: '#6b7280',
    icon: <HistoryOutlined />,
  };

  const newVal = formatEntryValue(entry.new_value);
  const prevVal = entry.previous_value ? formatEntryValue(entry.previous_value) : null;

  return (
    <div>
      <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'flex-start', marginBottom: '4px' }}>
        <Tag color={config.color} style={{ margin: 0 }}>
          {config.label}
        </Tag>
        <Text type="secondary" style={{ fontSize: '0.8rem', flexShrink: 0 }}>
          {new Date(entry.created_at).toLocaleString()}
        </Text>
      </div>
      <div style={{ fontSize: '0.9rem', color: '#333' }}>
        {prevVal && (
          <span>
            <Text delete type="danger">{prevVal}</Text>
            {' → '}
          </span>
        )}
        <Text strong style={{ color: '#059669' }}>{newVal}</Text>
      </div>
      {entry.rationale && (
        <Text type="secondary" italic style={{ display: 'block', marginTop: '4px', fontSize: '0.85rem' }}>
          Rationale: {entry.rationale}
        </Text>
      )}
      <Text type="secondary" style={{ display: 'block', marginTop: '2px', fontSize: '0.8rem' }}>
        By: {entry.changed_by}
      </Text>
    </div>
  );
}

export function ActivityFeed({ experimentId }: ActivityFeedProps) {
  const [filter, setFilter] = useState<FilterType>('All');
  const [commentsPage, setCommentsPage] = useState(1);
  const perPage = 20;

  const { data: commentsData, isLoading: commentsLoading } = useQuery({
    queryKey: ['comments', experimentId, commentsPage],
    queryFn: () => commentsApi.list(experimentId, commentsPage, perPage),
  });

  const { data: historyData, isLoading: historyLoading } = useQuery({
    queryKey: ['history', experimentId],
    queryFn: () => historyApi.list(experimentId),
  });

  const isLoading = commentsLoading || historyLoading;

  const comments = commentsData?.comments ?? [];
  const historyEntries = historyData ?? [];
  const totalComments = commentsData?.total ?? 0;

  // Merge and sort
  const items: TimelineItem[] = [];

  if (filter === 'All' || filter === 'Comments') {
    comments.forEach((c) => {
      items.push({ kind: 'comment', date: c.created_at, comment: c });
    });
  }

  if (filter === 'All' || filter === 'System Events') {
    historyEntries.forEach((h) => {
      items.push({ kind: 'history', date: h.created_at, history: h });
    });
  }

  items.sort((a, b) => new Date(b.date).getTime() - new Date(a.date).getTime());

  const timelineItems = items.map((item) => {
    if (item.kind === 'comment' && item.comment) {
      const c = item.comment;
      return {
        key: `comment-${c.id}`,
        color: '#2563eb',
        dot: <CommentOutlined style={{ fontSize: '14px' }} />,
        children: (
          <CommentItem comment={c} experimentId={experimentId} />
        ),
      };
    }
    if (item.kind === 'history' && item.history) {
      const h = item.history;
      const config = ENTRY_TYPE_CONFIG[h.entry_type];
      return {
        key: `history-${h.id}`,
        color: config?.color ?? '#6b7280',
        dot: config?.icon ?? <HistoryOutlined style={{ fontSize: '14px' }} />,
        children: <HistoryItem entry={h} />,
      };
    }
    return { key: 'unknown', children: null };
  });

  return (
    <Card
      title="Activity"
      extra={
        <Segmented
          options={['All', 'Comments', 'System Events']}
          value={filter}
          onChange={(val) => {
            setFilter(val as FilterType);
            setCommentsPage(1);
          }}
          size="small"
        />
      }
      styles={{ body: { paddingTop: '16px' } }}
    >
      {isLoading ? (
        <div style={{ textAlign: 'center', padding: '30px', color: '#666' }}>
          Loading activity...
        </div>
      ) : items.length === 0 ? (
        <div style={{ textAlign: 'center', padding: '30px', color: '#999' }}>
          No activity yet.
        </div>
      ) : (
        <>
          <Timeline items={timelineItems} />

          {(filter === 'All' || filter === 'Comments') && totalComments > perPage && (
            <div style={{ display: 'flex', justifyContent: 'center', marginTop: '16px' }}>
              <Pagination
                current={commentsPage}
                pageSize={perPage}
                total={totalComments}
                onChange={(page) => setCommentsPage(page)}
                size="small"
                showSizeChanger={false}
              />
            </div>
          )}
        </>
      )}
    </Card>
  );
}
