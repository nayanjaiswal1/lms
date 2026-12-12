---
kind: lesson
stable_key: interview-prep-45/note-lld-design-judgment-calls
course: interview-prep-45
section: lld
section_title: Low-Level Design
section_position: 5
title: 'Notes: LLD Judgment Calls — Pattern Boundaries, State Design, Timers and Singleton Gotchas'
position: 100
estimated_minutes: 25
source:
  - knowledge/System Design/LLD/lld-patterns-and-problems.md
---

This lesson adds the reasoning that sits *between* the pattern lessons and the worked problems. It assumes "Creational Patterns" (Singleton, registry-backed Factory), "Structural Patterns" (Adapter vs Facade, Proxy vs Decorator), "Behavioral Patterns I" and "Behavioral Patterns II and Anti-Patterns" (Strategy vs State, Observer, Chain of Responsibility), "Design a Vending Machine and an ATM" and "Design an Elevator System", and does not repeat them. What it adds: the Decorator / Strategy / Chain of Responsibility triad, a rule for when a Factory is worth having, how to decide how many states a state machine needs, why side effects should go through one chokepoint, a State-pattern elevator whose door closes on a timer, and three Python Singleton traps that interviewers like to probe.

## Decorator vs Strategy vs Chain of Responsibility

All three put an object behind an interface and delegate to it, so they get mixed up. Ask one question: **what happens to the original behaviour?**

| Pattern | What it does to the behaviour | How many run | Can it stop early? |
|---|---|---|---|
| **Strategy** | **Replaces** it. One algorithm is chosen in place of another. | Exactly one | Not applicable |
| **Decorator** | **Layers** extra behaviour around it. The wrapped object always runs. | Every layer, every time | Not by design. Each layer is expected to call the inner one. |
| **Chain of Responsibility** | **Routes** the request along a line of handlers. | Zero to all | Yes. Any handler can stop the chain. |

```python
# Strategy: pick ONE pricing rule; the others never run.
checkout = Checkout(pricing=FestiveDiscount())

# Decorator: every layer runs, outermost first; BufferedReader(FileReader(f)) in Java is the same idea.
sender = Retrying(Logging(SmsSender()))

# Chain: auth may reject the request, and then rate limiting and the handler never see it.
auth.set_next(rate_limit).set_next(handler)
```

A good way to say it in an interview: "Strategy swaps the engine, Decorator bolts accessories onto the engine, and a Chain is a row of checkpoints the request may never get past." Web middleware (Express `next()`, Django middleware) sits between the two, which is why the earlier lessons list it under both. Structurally each layer wraps the next one like a Decorator. But a layer may skip `next()` and end the request, and that ability to stop is what makes it behave as a Chain. If an interviewer asks, name both and explain the difference.

## When a Factory earns its place

A Factory and a Strategy often appear together: the factory decides **which object to create**, and the created object is then used **through a Strategy interface**. A payment flow is the standard example. `PaymentFactory.create("upi")` returns a `PaymentStrategy`, and checkout just calls `pay()`.

Before you add the factory, check **where the choice comes from**:

| The choice is... | Example | Do this |
|---|---|---|
| Made at runtime, for each call, from user or string input | The payment method a customer picks at checkout | A Factory (registry-backed, so new types do not change it) |
| A fixed system setting, decided once at startup | Which spot-finding rule a parking lot uses | Inject the object directly: `ParkingLot(spot_finder=NearestSpotFinder())` |

A factory for a setting chosen once adds a layer with no benefit. The constructor already lets you choose the implementation, and tests can still pass in a fake. Saying "I'd add a factory only if this changed per request" shows that you know the cost of extra indirection.

## How many states does a state machine need?

### Split states by what the user can do, not by why you got there

Consider a vending machine where the selected code is invalid, or valid but sold out. Internally these are two different causes. For the user, the options are the same: choose another product, or get a refund. **If two situations allow exactly the same actions and transitions, they are one state.** Make them separate states only when the allowed actions actually differ. Every extra state adds transitions you must write and test.

The reverse also holds. If "sold out" should lock the keypad until a technician restocks the machine, it now allows different actions, so it needs its own state.

### Keep transitions and actions separate when you trace a flow

A state-changing call such as `select_product()` can move the machine into `DispensingState`. The new state's own action (`dispense()`) is a separate step. The design can trigger it automatically from `on_enter`, or the caller can trigger it explicitly. Both are valid, but say which one you chose. When you walk the interviewer through a flow, list the transition and the action as two steps. Many bugs come from assuming a state's action already ran just because the machine entered that state. A classic example is a dispensing state that never moves back to idle, so the machine stays stuck.

### An `on_enter` hook keeps entry work in one place

If something must happen *every time* a state is entered, such as starting a timer or beginning to move, put it in the state's `on_enter`. Do not copy it into each caller that causes the transition. The elevator below uses this.

## Centralise side effects in one chokepoint

Suppose the elevator display must update whenever the floor changes. You could call `notify_observers()` at each place that changes the floor: inside the moving state, in the reset logic, in the maintenance override. Sooner or later someone adds a new code path and forgets the call. Nothing crashes. The display simply goes **stale without any error**. This kind of silent bug is worse than a loud one, because it can stay in production for a long time before anyone notices.

The fix is to make the side effect impossible to skip. Route every change through one setter and notify there:

```python
@property
def current_floor(self) -> int:
    return self._floor

@current_floor.setter
def current_floor(self, value: int) -> None:
    self._floor = value
    for o in list(self._observers):   # every change, from any path, notifies
        o.update(value)
```

Use the same rule for audit logging, cache invalidation and metrics. If something must happen whenever X changes, attach it to the single place where X changes.

## Worked example: a State-pattern elevator with an auto-closing door

The main elevator lesson focuses on dispatching and uses enums with a `step()` tick. This version focuses on a single car's **state machine**, and it adds something that lesson does not: **behaviour driven by time**. The door closes by itself after a few seconds unless someone selects a floor first.

- **Idle**: `select_floor` moves to Moving.
- **Moving**: ignores manual input. On entry, it steps one floor at a time through the setter, so observers are notified, then moves to DoorOpen.
- **DoorOpen**: starts the auto-close timer on entry. `select_floor` cancels the timer and moves to Moving. `close_door` (manual, or from the timer) moves to Idle.

```python
import threading
from abc import ABC, abstractmethod


class FloorObserver(ABC):
    @abstractmethod
    def update(self, floor: int) -> None: ...


class DisplayPanel(FloorObserver):
    def __init__(self):
        self.shown: list[int] = []
    def update(self, floor: int) -> None:
        self.shown.append(floor)


class State(ABC):
    def on_enter(self, car: "Car") -> None: pass
    def select_floor(self, car: "Car", floor: int) -> str: return "ignored"
    def close_door(self, car: "Car") -> str: return "ignored"


class IdleState(State):
    def select_floor(self, car, floor):
        car.target = floor
        car.transition(MovingState())
        return "moving"


class MovingState(State):
    def on_enter(self, car):
        while car.current_floor != car.target:
            step = 1 if car.target > car.current_floor else -1
            car.current_floor = car.current_floor + step   # the setter notifies observers
        car.transition(DoorOpenState())


class DoorOpenState(State):
    def on_enter(self, car):
        car.start_door_timer()

    def select_floor(self, car, floor):
        car.cancel_door_timer()
        car.target = floor
        car.transition(MovingState())
        return "moving"

    def close_door(self, car):
        car.cancel_door_timer()
        car.transition(IdleState())
        return "closed"


class Car:
    def __init__(self, door_seconds: float = 5.0):
        self._lock = threading.RLock()       # re-entrant: transitions call back into the car
        self._floor = 0
        self._observers: list[FloorObserver] = []
        self._timer: threading.Timer | None = None
        self._timer_gen = 0
        self.door_seconds = door_seconds
        self.target = 0
        self.state: State = IdleState()

    @property
    def current_floor(self) -> int:
        return self._floor

    @current_floor.setter
    def current_floor(self, value: int) -> None:
        self._floor = value
        for o in list(self._observers):
            o.update(value)

    def subscribe(self, o: FloorObserver) -> None:
        self._observers.append(o)

    def transition(self, new_state: State) -> None:
        self.state = new_state
        new_state.on_enter(self)

    # Every public entry point takes the same lock as the timer callback.
    def select_floor(self, floor: int) -> str:
        with self._lock:
            return self.state.select_floor(self, floor)

    def close_door(self) -> str:
        with self._lock:
            return self.state.close_door(self)

    def start_door_timer(self) -> None:
        self._timer_gen += 1
        self._timer = threading.Timer(self.door_seconds, self._on_door_timeout,
                                      args=(self._timer_gen,))
        self._timer.daemon = True
        self._timer.start()

    def cancel_door_timer(self) -> None:
        self._timer_gen += 1                  # also invalidates a callback already waiting on the lock
        if self._timer is not None:
            self._timer.cancel()
            self._timer = None

    def _on_door_timeout(self, gen: int) -> None:
        with self._lock:
            if gen != self._timer_gen:        # stale timer: someone already moved on
                return
            self.state.close_door(self)


panel = DisplayPanel()
car = Car(door_seconds=0.2)
car.subscribe(panel)
car.select_floor(3)
print(type(car.state).__name__, panel.shown)   # DoorOpenState [1, 2, 3]
```

Three details are worth saying out loud, because they are what make timers hard:

1. **The timer runs on a different thread.** `threading.Timer` (or Java's `Timer`/`TimerTask`) calls back on its own thread. That callback must take **the same lock** as the public methods. Otherwise a timeout and a button press can change the state at the same time.
2. **Cancelling is not enough by itself.** `cancel()` does nothing if the timer has already fired and its callback is waiting for the lock. The **generation counter** handles this: each cancel or restart increases it, and a callback whose generation is out of date does nothing. This is the same idea as a fencing token.
3. **Time makes tests slow and flaky.** In production, inject a clock or scheduler so tests can move time forward without waiting. This is why the main elevator lesson uses a `step()` tick instead of real threads. The timer version shows the real-world complexity, and the tick version is how you keep it testable.

## Python Singleton traps

The creational patterns lesson shows a thread-safe singleton that uses `__new__` with double-checked locking. Three follow-up traps come up in interviews:

**1. `__new__` returns the same object, but `__init__` still runs on every call.** The class below silently clears its shared state each time someone calls `Config()`:

```python
class Config:
    _instance = None
    def __new__(cls):
        if cls._instance is None:
            cls._instance = super().__new__(cls)
        return cls._instance
    def __init__(self):
        self.values = {}            # runs on EVERY Config() call

a = Config(); a.values["region"] = "eu"
b = Config()
print(a is b, a.values)             # True {}  <- the data is gone
```

Fix: set up the state inside `__new__` (as the lesson's version does), or guard `__init__` with an "already initialised" flag.

**2. A decorator-based singleton replaces the class with a function.** `@singleton` that returns a `get_instance` closure looks clean, but the name `Database` now refers to a function. Then `isinstance(x, Database)` raises `TypeError`, and you can no longer subclass it or call its classmethods.

**3. A metaclass is the cleanest reusable version.** It intercepts the *call* to the class, so `__init__` runs only once, and the class remains a real class:

```python
import threading

class SingletonMeta(type):
    _instances: dict = {}
    _lock = threading.Lock()

    def __call__(cls, *args, **kwargs):
        if cls not in cls._instances:
            with cls._lock:
                if cls not in cls._instances:
                    cls._instances[cls] = super().__call__(*args, **kwargs)
        return cls._instances[cls]

class Logger(metaclass=SingletonMeta):
    def __init__(self):
        self.lines: list[str] = []

assert Logger() is Logger() and isinstance(Logger(), Logger)
```

Even so, the creational patterns lesson's advice still wins: prefer a module-level instance or one injected object over any hand-written singleton.

```knowledge-check
{ "questions": [
    { "id": "ip45-note-lld-judgment-q1", "type": "mcq",
      "prompt": "A request passes through auth, rate limiting and logging, and auth can reject it so later steps never run. Which pattern is this?",
      "options": [
        {"id":"a","text":"Decorator, because each step wraps the next"},
        {"id":"b","text":"Chain of Responsibility, because any handler can stop the request from going further"},
        {"id":"c","text":"Strategy, because one handler is chosen"},
        {"id":"d","text":"Observer, because every handler is notified"}
      ],
      "correct": "b",
      "explanation": "Every Decorator layer always runs and calls the inner object. Being able to stop partway is what makes this a Chain of Responsibility." },
    { "id": "ip45-note-lld-judgment-q2", "type": "mcq",
      "prompt": "A door auto-close timer was cancelled, but the door still closed immediately after the user selected a new floor. What is the most likely cause?",
      "options": [
        {"id":"a","text":"The timer duration was too short"},
        {"id":"b","text":"The timer had already fired and its callback was waiting for the lock, so cancel() had no effect; the callback needs a generation check to discard stale timeouts"},
        {"id":"c","text":"threading.Timer cannot be cancelled"},
        {"id":"d","text":"The observer list was modified during iteration"}
      ],
      "correct": "b",
      "explanation": "cancel() only stops a timer that has not fired yet. A callback that is already running must check that it is still current, for example with a generation counter, before it acts." },
    { "id": "ip45-note-lld-judgment-q3", "type": "mcq",
      "prompt": "A Python singleton uses __new__ to return one shared instance and also defines __init__ that sets self.cache = {}. What happens on the second call?",
      "options": [
        {"id":"a","text":"A new object is created"},
        {"id":"b","text":"Nothing; __init__ only runs once"},
        {"id":"c","text":"The same object is returned, but __init__ runs again and clears the cache"},
        {"id":"d","text":"Python raises a TypeError"}
      ],
      "correct": "c",
      "explanation": "Python calls __init__ on whatever __new__ returns, every time. Set up the state in __new__, guard __init__, or use a metaclass whose __call__ skips construction after the first call." }
] }
```

## Quick recap

- **Strategy replaces, Decorator layers, Chain routes and can stop.** Middleware wraps like a Decorator but behaves as a Chain because it can stop.
- **Use a Factory only for a per-call runtime choice.** For a setting chosen once, inject the object directly.
- **States are defined by allowed actions, not causes.** Merge situations that allow the same actions. Treat a transition and the new state's action as separate steps, and put entry work in `on_enter`.
- **Put each side effect in one chokepoint**, such as a setter, so it cannot be skipped by accident. Missed notifications fail silently.
- **Timers bring threads into the design.** Use one shared lock, discard stale callbacks with a generation token, and inject a clock so tests stay fast.
- **Python singletons:** `__init__` runs again with a `__new__` singleton, a decorator singleton breaks `isinstance`, and a metaclass works correctly. A module-level instance or DI is usually the better answer.
