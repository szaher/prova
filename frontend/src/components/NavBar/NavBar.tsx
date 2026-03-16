import { useNavigate } from 'react-router-dom';
import { Layout, Menu, Avatar, Tag, Button, Space } from 'antd';
import { UserOutlined, LogoutOutlined } from '@ant-design/icons';
import { useAuth } from '../../hooks/useAuth';
import type { UserRole } from '../../types';

interface NavBarProps {
  currentPath: string;
}

export function NavBar({ currentPath }: NavBarProps) {
  const { user, logout, hasRole } = useAuth();
  const navigate = useNavigate();

  const links: { path: string; label: string; minRole?: UserRole }[] = [
    { path: '/portfolio', label: 'Portfolio' },
    { path: '/ideas', label: 'Ideas' },
    { path: '/timeline', label: 'Timeline' },
    { path: '/experiments/new', label: 'New Experiment', minRole: 'editor' },
    { path: '/review', label: 'Review Summary' },
    { path: '/admin/users', label: 'User Management', minRole: 'admin' },
    { path: '/settings/notifications', label: 'Notifications' },
  ];

  const visibleLinks = links.filter(link => !link.minRole || hasRole(link.minRole));

  // Determine which menu key is selected
  const selectedKey = visibleLinks.find(
    link => currentPath === link.path || currentPath.startsWith(link.path + '/')
  )?.path;

  const menuItems = visibleLinks.map(link => ({
    key: link.path,
    label: link.label,
  }));

  const roleColorMap: Record<UserRole, string> = {
    admin: 'red',
    editor: 'blue',
    viewer: 'default',
  };

  return (
    <Layout.Header
      style={{
        display: 'flex',
        alignItems: 'center',
        justifyContent: 'space-between',
        padding: '0 24px',
      }}
    >
      <div style={{ display: 'flex', alignItems: 'center', flex: 1 }}>
        <div
          style={{
            fontSize: '1.1rem',
            fontWeight: 700,
            color: 'white',
            marginRight: '24px',
            cursor: 'pointer',
            whiteSpace: 'nowrap',
          }}
          onClick={() => navigate('/portfolio')}
        >
          AI Experiment Hub
        </div>

        <Menu
          theme="dark"
          mode="horizontal"
          selectedKeys={selectedKey ? [selectedKey] : []}
          items={menuItems}
          onClick={({ key }) => navigate(key)}
          style={{ flex: 1, minWidth: 0 }}
        />
      </div>

      {user && (
        <Space size="middle" style={{ marginLeft: 16 }}>
          <Space size="small">
            <Avatar size="small" icon={<UserOutlined />} />
            <span style={{ color: 'rgba(255,255,255,0.85)' }}>{user.display_name}</span>
            <Tag color={roleColorMap[user.role]} style={{ marginInlineEnd: 0 }}>
              {user.role.toUpperCase()}
            </Tag>
          </Space>
          <Button
            type="text"
            icon={<LogoutOutlined />}
            onClick={() => logout()}
            style={{ color: 'rgba(255,255,255,0.65)' }}
          >
            Logout
          </Button>
        </Space>
      )}
    </Layout.Header>
  );
}
