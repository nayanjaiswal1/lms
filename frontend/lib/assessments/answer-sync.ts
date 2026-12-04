export type SendAnswer<V> = (questionId: string, value: V) => Promise<{ ok: boolean; error?: string }>;

export class AnswerSync<V> {
  private latest = new Map<string, V>();
  private failed = new Set<string>();
  private inflight = new Set<Promise<unknown>>();

  constructor(private readonly send: SendAnswer<V>) {}

  save(questionId: string, value: V): Promise<{ ok: boolean; error?: string }> {
    this.latest.set(questionId, value);
    const request = this.send(questionId, value)
      .catch(() => ({ ok: false, error: "Couldn't reach the server." }))
      .then((result) => {
        if (this.latest.get(questionId) === value) {
          if (result.ok) this.failed.delete(questionId);
          else this.failed.add(questionId);
        }
        return result;
      });
    this.inflight.add(request);
    void request.finally(() => this.inflight.delete(request));
    return request;
  }

  async settle(): Promise<number> {
    await Promise.all(this.inflight);
    await Promise.all([...this.failed].map((id) => this.save(id, this.latest.get(id) as V)));
    return this.failed.size;
  }
}
