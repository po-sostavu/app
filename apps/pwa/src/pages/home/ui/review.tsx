import { useState } from 'react';

import { Button, Modal, NativeSelect, Stack } from '@mantine/core';

import { record } from '@/shared/analytics';
import { useNotify } from '@/shared/ui';

const questions = [
  ['csat', 'Насколько вы довольны разбором?', '1 — совсем не доволен, 5 — полностью доволен'],
  ['ces', 'Насколько легко было проверить состав?', '1 — очень сложно, 5 — очень легко'],
  ['nps', 'Посоветуете ПоСоставу знакомым?', '0 — точно нет, 10 — точно да'],
] as const;

export function Review() {
  const [opened, setOpened] = useState(false);
  const [sent, setSent] = useState(false);
  const notify = useNotify();
  if (sent) return null;
  return (
    <>
      <Button variant="subtle" onClick={() => setOpened(true)}>
        Оценить проверку
      </Button>
      <Modal
        opened={opened}
        onClose={() => setOpened(false)}
        title="Ваша оценка"
        centered
        closeButtonProps={{ 'aria-label': 'Закрыть опрос' }}
      >
        <form
          onSubmit={(event) => {
            event.preventDefault();
            const form = new FormData(event.currentTarget);
            record({
              kind: 'feedback_submitted',
              csat: Number(form.get('csat')),
              ces: Number(form.get('ces')),
              nps: Number(form.get('nps')),
            });
            setSent(true);
            notify('success', 'Спасибо за оценку');
          }}
        >
          <Stack>
            {questions.map(([name, label, description]) => (
              <NativeSelect
                key={name}
                name={name}
                label={label}
                description={description}
                required
                defaultValue=""
                size="md"
                data={[
                  { value: '', label: 'Выберите оценку', disabled: true },
                  ...(name === 'nps'
                    ? ['0', '1', '2', '3', '4', '5', '6', '7', '8', '9', '10']
                    : ['1', '2', '3', '4', '5']),
                ]}
              />
            ))}
            <Button type="submit">Отправить оценку</Button>
          </Stack>
        </form>
      </Modal>
    </>
  );
}
