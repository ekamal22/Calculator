import { render, screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import type { ComponentType } from 'react';
import App from './App';
import type { ModeDefinition } from './modes/registry';
import type { ModeProps } from './modes/types';
import { expectNoAxeViolations, response, servicesWith } from './test/render';

const services = servicesWith(() => Promise.resolve(response('1', '1')));

function Fake({ label }: { label: string }): ComponentType<ModeProps> {
  return function FakeMode({ active }: ModeProps) {
    return (
      <div>
        <input aria-label={`${label} field`} />
        <span>{active ? `${label} active` : `${label} hidden`}</span>
      </div>
    );
  };
}

const twoModes: readonly ModeDefinition[] = [
  { id: 'one', label: 'One', load: () => Promise.resolve({ default: Fake({ label: 'One' }) }) },
  { id: 'two', label: 'Two', load: () => Promise.resolve({ default: Fake({ label: 'Two' }) }) },
];

describe('App with the real registry', () => {
  it('shows Scientific mode without a tab bar while it is the only mode', async () => {
    render(<App services={services} />);
    expect(await screen.findByRole('textbox', { name: 'Expression' })).toBeInTheDocument();
    expect(screen.queryByRole('tablist')).not.toBeInTheDocument();
    expect(screen.getByRole('heading', { level: 1, name: 'Calculator' })).toBeInTheDocument();
  });

  it('has no axe violations', async () => {
    const { container } = render(<App services={services} />);
    await screen.findByRole('textbox', { name: 'Expression' });
    await expectNoAxeViolations(container);
  });

  it('falls back to the first mode for an unknown hash', async () => {
    window.location.hash = '#nonsense';
    render(<App services={services} />);
    expect(await screen.findByRole('textbox', { name: 'Expression' })).toBeVisible();
  });
});

describe('App with several modes', () => {
  it('builds a tab bar from the registry and selects the first mode', async () => {
    render(<App services={services} modeList={twoModes} />);
    expect(await screen.findByText('One active')).toBeInTheDocument();
    expect(screen.getAllByRole('tab').map((t) => t.textContent)).toEqual(['One', 'Two']);
    expect(screen.queryByText('Two hidden')).not.toBeInTheDocument();
  });

  it('loads a mode on first visit, keeps it mounted afterwards, and updates the hash', async () => {
    render(<App services={services} modeList={twoModes} />);
    await screen.findByText('One active');
    await userEvent.type(screen.getByRole('textbox', { name: 'One field' }), 'kept');

    await userEvent.click(screen.getByRole('tab', { name: 'Two' }));
    expect(await screen.findByText('Two active')).toBeInTheDocument();
    expect(window.location.hash).toBe('#two');
    expect(screen.getByText('One hidden')).not.toBeVisible();

    await userEvent.click(screen.getByRole('tab', { name: 'One' }));
    expect(await screen.findByText('One active')).toBeInTheDocument();
    expect(screen.getByRole('textbox', { name: 'One field' })).toHaveValue('kept');
  });

  it('links each tab to its panel', async () => {
    render(<App services={services} modeList={twoModes} />);
    await screen.findByText('One active');
    const panel = screen.getByRole('tabpanel', { name: 'One' });
    expect(panel).toHaveAttribute('id', 'panel-one');
    expect(screen.getByRole('tab', { name: 'One' })).toHaveAttribute('aria-controls', 'panel-one');
  });

  it('starts on the mode named in the hash and follows hash changes', async () => {
    window.location.hash = '#two';
    render(<App services={services} modeList={twoModes} />);
    expect(await screen.findByText('Two active')).toBeInTheDocument();
    window.location.hash = '#one';
    window.dispatchEvent(new HashChangeEvent('hashchange'));
    await waitFor(() => {
      expect(screen.getByRole('tab', { name: 'One' })).toHaveAttribute('aria-selected', 'true');
    });
    expect(await screen.findByText('One active')).toBeInTheDocument();
  });

  it('has no axe violations with tabs', async () => {
    const { container } = render(<App services={services} modeList={twoModes} />);
    await screen.findByText('One active');
    await expectNoAxeViolations(container);
  });
});
