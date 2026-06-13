'use client';

import { useRouter } from 'next/navigation';
import { Button, Container, Paper, PasswordInput, Stack, TextInput, Title } from '@mantine/core';
import { notifications } from '@mantine/notifications';
import { useForm } from 'react-hook-form';
import { zodResolver } from '@hookform/resolvers/zod';
import { axiosInstance } from '@/lib/api/mutator';
import { loginSchema, type LoginInput } from '@/schemas/loginSchema';
import { useAuthStore } from '@/stores/authStore';

type LoginResponse = {
  success: boolean;
  message: string;
  data: {
    access_token: string;
    refresh_token: string;
    user: {
      id: number;
      username: string;
      email: string;
      role: string;
    };
  };
};

export default function LoginPage() {
  const router = useRouter();
  const setTokens = useAuthStore((state) => state.setTokens);
  const setUser = useAuthStore((state) => state.setUser);
  const { register, handleSubmit, formState: { errors, isSubmitting } } = useForm<LoginInput>({
    resolver: zodResolver(loginSchema),
  });

  const onSubmit = async (values: LoginInput) => {
    try {
      const response = await axiosInstance.post<LoginResponse>('/auth/login', values);
      setTokens(response.data.data.access_token, response.data.data.refresh_token);
      setUser(response.data.data.user);
      notifications.show({ title: 'Signed in', message: 'Login successful' });
      router.push('/dashboard');
    } catch {
      notifications.show({ color: 'red', title: 'Login failed', message: 'Check your credentials' });
    }
  };

  return (
    <Container size="xs" py="xl">
      <Paper withBorder shadow="md" radius="lg" p="xl">
        <Stack component="form" onSubmit={handleSubmit(onSubmit)} gap="md">
          <Title order={2}>Login</Title>
          <TextInput label="Username" error={errors.username?.message} {...register('username')} />
          <PasswordInput label="Password" error={errors.password?.message} {...register('password')} />
          <Button type="submit" loading={isSubmitting}>Sign in</Button>
        </Stack>
      </Paper>
    </Container>
  );
}
