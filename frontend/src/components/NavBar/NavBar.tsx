import { useAuth } from '../../hooks/useAuth';

interface NavBarProps {
  currentPath: string;
}

export function NavBar({ currentPath }: NavBarProps) {
  const { user, logout } = useAuth();

  const links = [
    { path: '/portfolio', label: 'Portfolio' },
    { path: '/experiments/new', label: 'New Experiment', minRole: 'editor' as const },
    { path: '/review', label: 'Review Summary' },
  ];

  return (
    <nav
      style={{
        display: 'flex',
        alignItems: 'center',
        justifyContent: 'space-between',
        padding: '0 2rem',
        height: '56px',
        backgroundColor: '#111827',
        color: 'white',
        boxShadow: '0 1px 3px rgba(0,0,0,0.3)',
      }}
    >
      <div style={{ display: 'flex', alignItems: 'center', gap: '2rem' }}>
        <a
          href="/portfolio"
          style={{
            fontSize: '1.1rem',
            fontWeight: 700,
            color: 'white',
            textDecoration: 'none',
          }}
        >
          AI Experiment Hub
        </a>

        <div style={{ display: 'flex', gap: '0.25rem' }}>
          {links.map((link) => {
            const isActive = currentPath === link.path || currentPath.startsWith(link.path + '/');
            return (
              <a
                key={link.path}
                href={link.path}
                style={{
                  padding: '0.5rem 1rem',
                  borderRadius: '0.375rem',
                  fontSize: '0.875rem',
                  fontWeight: 500,
                  color: isActive ? 'white' : '#9ca3af',
                  backgroundColor: isActive ? '#374151' : 'transparent',
                  textDecoration: 'none',
                  transition: 'background-color 0.15s',
                }}
              >
                {link.label}
              </a>
            );
          })}
        </div>
      </div>

      <div style={{ display: 'flex', alignItems: 'center', gap: '1rem', fontSize: '0.875rem' }}>
        {user && (
          <>
            <span style={{ color: '#9ca3af' }}>
              {user.display_name}
              <span
                style={{
                  marginLeft: '0.5rem',
                  padding: '0.125rem 0.5rem',
                  borderRadius: '0.25rem',
                  fontSize: '0.75rem',
                  fontWeight: 600,
                  backgroundColor: '#374151',
                  color: '#d1d5db',
                  textTransform: 'uppercase',
                }}
              >
                {user.role}
              </span>
            </span>
            <button
              onClick={() => logout()}
              style={{
                padding: '0.375rem 0.75rem',
                fontSize: '0.8rem',
                backgroundColor: 'transparent',
                border: '1px solid #4b5563',
                borderRadius: '0.375rem',
                color: '#9ca3af',
                cursor: 'pointer',
              }}
            >
              Logout
            </button>
          </>
        )}
      </div>
    </nav>
  );
}
