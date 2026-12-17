import { screen } from '@testing-library/react';
import { describe, expect, it, vi } from 'vitest';
import { useServices } from '../api/services';
import { fakeServices, renderWithServices, response, servicesWith } from './render';

describe('fakeServices', () => {
  it('returns the services a test provides', async () => {
    const evaluate = vi.fn(() => Promise.resolve(response('1+1', '2')));
    const services = fakeServices({ scientific: { evaluate } });
    await expect(services.scientific.evaluate({ expression: '1+1' })).resolves.toEqual(
      response('1+1', '2'),
    );
    expect(evaluate).toHaveBeenCalledTimes(1);
  });

  it('lets a mode read a feature the test did not provide, and fails when it is used', () => {
    // Destructuring every feature must be safe: a hidden or unrelated mode may do it.
    const { scientific } = fakeServices();
    expect(typeof scientific.evaluate).toBe('function');
    expect(() => scientific.evaluate({ expression: '1' })).toThrow(
      'Unexpected call to services.scientific.evaluate',
    );
  });

  it('needs no change when a feature is added to ApiServices', () => {
    const services = fakeServices() as unknown as Record<string, { run: () => void }>;
    expect(() => services['futureFeature']?.run()).toThrow('services.futureFeature.run');
  });

  it('is not mistaken for a thenable', async () => {
    const services = fakeServices();
    await expect(Promise.resolve(services)).resolves.toBe(services);
  });

  it('works through the services context', () => {
    function Probe() {
      const { scientific } = useServices();
      return <p>{typeof scientific.evaluate}</p>;
    }
    renderWithServices(<Probe />, fakeServices());
    expect(screen.getByText('function')).toBeInTheDocument();
  });

  it('keeps servicesWith as the Scientific shorthand', async () => {
    const services = servicesWith(() => Promise.resolve(response('2', '2')));
    await expect(services.scientific.evaluate({ expression: '2' })).resolves.toEqual(
      response('2', '2'),
    );
  });
});
