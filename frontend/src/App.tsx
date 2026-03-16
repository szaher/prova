import { BrowserRouter, Routes, Route, Navigate, useLocation } from 'react-router-dom';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { ConfigProvider, App as AntdApp, Layout } from 'antd';
import 'antd/dist/reset.css';
import theme from './theme/antd-theme';
import { AuthProvider, RequireAuth } from './hooks/useAuth';
import { NavBar } from './components/NavBar';
import NewExperimentPage from './pages/NewExperiment';
import { Portfolio } from './pages/Portfolio';
import { ExperimentDetailPage } from './pages/ExperimentDetail';
import { ReviewSummaryPage } from './pages/ReviewSummary';
import AdminUsers from './pages/AdminUsers';
import { NotificationSettingsPage } from './pages/NotificationSettings';
import { IdeasListPage } from './pages/IdeasList';
import { IdeaDetailPage } from './pages/IdeaDetail';
import { TimelinePage } from './pages/Timeline';

const queryClient = new QueryClient({
  defaultOptions: {
    queries: {
      retry: 1,
      refetchOnWindowFocus: false,
    },
  },
});

function AppLayout() {
  const location = useLocation();

  return (
    <Layout style={{ minHeight: '100vh' }}>
      <NavBar currentPath={location.pathname} />
      <Layout.Content>
        <Routes>
          <Route path="/" element={<Navigate to="/portfolio" replace />} />
          <Route
            path="/portfolio"
            element={
              <RequireAuth minRole="viewer">
                <Portfolio />
              </RequireAuth>
            }
          />
          <Route
            path="/experiments/new"
            element={
              <RequireAuth minRole="editor">
                <NewExperimentPage />
              </RequireAuth>
            }
          />
          <Route
            path="/experiments/:experimentId"
            element={
              <RequireAuth minRole="viewer">
                <ExperimentDetailPage />
              </RequireAuth>
            }
          />
          <Route
            path="/review"
            element={
              <RequireAuth minRole="viewer">
                <ReviewSummaryPage />
              </RequireAuth>
            }
          />
          <Route
            path="/admin/users"
            element={
              <RequireAuth minRole="admin">
                <AdminUsers />
              </RequireAuth>
            }
          />
          <Route
            path="/timeline"
            element={
              <RequireAuth minRole="viewer">
                <TimelinePage />
              </RequireAuth>
            }
          />
          <Route
            path="/ideas"
            element={
              <RequireAuth minRole="viewer">
                <IdeasListPage />
              </RequireAuth>
            }
          />
          <Route
            path="/ideas/:ideaId"
            element={
              <RequireAuth minRole="viewer">
                <IdeaDetailPage />
              </RequireAuth>
            }
          />
          <Route
            path="/settings/notifications"
            element={
              <RequireAuth minRole="viewer">
                <NotificationSettingsPage />
              </RequireAuth>
            }
          />
        </Routes>
      </Layout.Content>
    </Layout>
  );
}

function App() {
  return (
    <ConfigProvider theme={theme}>
      <AntdApp>
        <QueryClientProvider client={queryClient}>
          <AuthProvider>
            <BrowserRouter>
              <AppLayout />
            </BrowserRouter>
          </AuthProvider>
        </QueryClientProvider>
      </AntdApp>
    </ConfigProvider>
  );
}

export default App;
