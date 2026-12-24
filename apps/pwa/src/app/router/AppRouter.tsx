import { Loader } from '@mantine/core';
import { BrowserRouter, Outlet, Route, Routes } from 'react-router';

import { HomePage } from '@/pages/home';
import { LimitsPage } from '@/pages/limits';
import { NotFoundPage } from '@/pages/not-found';
import { ProfilePage } from '@/pages/profile';

import { LoginScreen } from '@/features/login';

import { useProfile } from '@/entities/profile';

import { AppLayout } from '../layouts/AppLayout';

function SignedInRoutes() {
  const { signedIn, isPending } = useProfile();
  if (isPending) return <Loader aria-label="Загрузка" m="auto" />;
  return signedIn ? <Outlet /> : <LoginScreen />;
}

export function AppRouter() {
  return (
    <BrowserRouter>
      <Routes>
        <Route element={<AppLayout />}>
          <Route index element={<HomePage />} />
          <Route element={<SignedInRoutes />}>
            <Route path="limits" element={<LimitsPage />} />
            <Route path="profile" element={<ProfilePage />} />
          </Route>
          <Route path="*" element={<NotFoundPage />} />
        </Route>
      </Routes>
    </BrowserRouter>
  );
}
