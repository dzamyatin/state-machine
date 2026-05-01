package statemachine

import (
	"context"

	"github.com/dzamyatin/process-manager/pkg/db"
	"github.com/go-faster/errors"
)

type StateMachineFactory[
STATE any,
OBJECT any,
STATE_NAME ~string,
OBJECT_KEY any,
] struct {
	db            db.IDatabase
	stateRegistry IStateRegistry[STATE_NAME, STATE]
	getStateName  func(OBJECT) STATE_NAME
	setStateName  func(OBJECT, STATE_NAME)
	saveState     func(context.Context, OBJECT, db.ITx) error
	getState      func(context.Context, db.ITx, OBJECT_KEY) (OBJECT, error)
	initState     func(context.Context, db.ITx) (OBJECT, error)
	options       []Option[STATE, OBJECT, STATE_NAME, OBJECT_KEY]
}

func NewStateMachineFactory[
STATE any,
OBJECT any,
STATE_NAME ~string,
OBJECT_KEY any,
](
	db db.IDatabase,
	stateRegistry IStateRegistry[STATE_NAME, STATE],
	getStateName func(OBJECT) STATE_NAME,
	setStateName func(OBJECT, STATE_NAME),
	saveState func(context.Context, OBJECT, db.ITx) error,
	getState func(context.Context, db.ITx, OBJECT_KEY) (OBJECT, error),
	initState func(context.Context, db.ITx) (OBJECT, error),
	options ...Option[STATE, OBJECT, STATE_NAME, OBJECT_KEY],
) *StateMachineFactory[STATE, OBJECT, STATE_NAME, OBJECT_KEY] {
	return &StateMachineFactory[STATE, OBJECT, STATE_NAME, OBJECT_KEY]{
		db:            db,
		stateRegistry: stateRegistry,
		getStateName:  getStateName,
		setStateName:  setStateName,
		saveState:     saveState,
		getState:      getState,
		initState:     initState,
		options:       options,
	}
}

func (r *StateMachineFactory[STATE, OBJECT, STATE_NAME, OBJECT_KEY]) Init(
	ctx context.Context,
	tx db.ITx,
) (*StateMachine[STATE, OBJECT, STATE_NAME, OBJECT_KEY], error) {
	var (
		err error
		obj OBJECT
	)

	err = r.tx(ctx, tx, func(ctx context.Context, tx db.ITx) error {
		obj, err = r.initState(ctx, tx)
		if err != nil {

			return errors.Wrap(err, "init state")
		}

		return nil
	})
	if err != nil {

		return nil, errors.Wrap(err, "init state")
	}

	res, err := r.Get(ctx, obj)
	if err != nil {

		return nil, errors.Wrap(err, "get state while inited")
	}

	return res, nil
}

func (r *StateMachineFactory[STATE, OBJECT, STATE_NAME, OBJECT_KEY]) Get(
	ctx context.Context,
	object OBJECT,
) (*StateMachine[STATE, OBJECT, STATE_NAME, OBJECT_KEY], error) {
	m, err := newStateMachine[STATE, OBJECT, STATE_NAME, OBJECT_KEY](
		ctx,
		r.db,
		object,
		r.stateRegistry,
		r.getStateName,
		r.setStateName,
		r.saveState,
		r.getState,
		r.options...,
	)
	if err != nil {

		return nil, errors.Wrap(err, "create statemachine")
	}

	return m, nil
}

func (r *StateMachineFactory[STATE, OBJECT, STATE_NAME, OBJECT_KEY]) Load(
	ctx context.Context,
	id OBJECT_KEY,
	tx db.ITx,
) (*StateMachine[STATE, OBJECT, STATE_NAME, OBJECT_KEY], error) {
	var (
		object OBJECT
		err    error
	)
	fn := func(ctx context.Context, tx db.ITx) error {
		object, err = r.getState(ctx, tx, id)
		if err != nil {

			return errors.Wrap(err, "get state")
		}

		return nil
	}

	err = r.tx(ctx, tx, fn)
	if err != nil {

		return nil, errors.Wrap(err, "load statemachine")
	}

	st, err := r.Get(ctx, object)
	if err != nil {

		return nil, errors.Wrap(err, "load statemachine")
	}

	return st, nil
}

type StatePersist struct {
	StateName string
	Key       string
}

type IStatePersister interface {
	Load(ctx context.Context, key string) (StatePersist, bool, error)
	Save(ctx context.Context, value StatePersist) error
}

type IStateRegistry[STATE_NAME ~string, STATE any] interface {
	Get(STATE_NAME) (STATE, error)
}

type StateMachine[
STATE any,  //interface
OBJECT any, //main object
STATE_NAME ~string,
OBJECT_KEY any,
] struct {
	db            db.IDatabase
	object        OBJECT
	stateRegistry IStateRegistry[STATE_NAME, STATE]
	getStateName  func(OBJECT) STATE_NAME
	setStateName  func(OBJECT, STATE_NAME)
	saveState     func(context.Context, OBJECT, db.ITx) error
	getState      func(context.Context, db.ITx, OBJECT_KEY) (OBJECT, error)
	currentState  STATE

	afterReachStateFn ExecuterFunc[
		STATE,
		OBJECT,
		STATE_NAME,
		OBJECT_KEY,
	]
}

func WithAfterReachStateFn[
STATE any,
OBJECT any,
STATE_NAME ~string,
OBJECT_KEY any,
](fn ExecuterFunc[
	STATE,
	OBJECT,
	STATE_NAME,
	OBJECT_KEY,
]) Option[
	STATE,
	OBJECT,
	STATE_NAME,
	OBJECT_KEY,
] {
	return func(machine *StateMachine[STATE, OBJECT, STATE_NAME, OBJECT_KEY]) {
		machine.afterReachStateFn = fn
	}
}

type Option[
STATE any,
OBJECT any,
STATE_NAME ~string,
OBJECT_KEY any,
] func(machine *StateMachine[STATE, OBJECT, STATE_NAME, OBJECT_KEY])

func newStateMachine[
STATE any,
OBJECT any,
STATE_NAME ~string,
OBJECT_KEY any,
](
	ctx context.Context,
	db db.IDatabase,
	object OBJECT,
	stateRegistry IStateRegistry[STATE_NAME, STATE],
	getStateName func(OBJECT) STATE_NAME,
	setStateName func(OBJECT, STATE_NAME),
	saveState func(context.Context, OBJECT, db.ITx) error,
	getState func(context.Context, db.ITx, OBJECT_KEY) (OBJECT, error),
	options ...Option[
	STATE,
	OBJECT,
	STATE_NAME,
	OBJECT_KEY,
],
) (*StateMachine[STATE, OBJECT, STATE_NAME, OBJECT_KEY], error) {
	currentStateName := getStateName(object)

	currentState, err := stateRegistry.Get(currentStateName)
	if err != nil {

		return nil, errors.Wrap(err, "getting current state")
	}

	stateMachine := &StateMachine[STATE, OBJECT, STATE_NAME, OBJECT_KEY]{
		db:            db,
		object:        object,
		stateRegistry: stateRegistry,
		getStateName:  getStateName,
		setStateName:  setStateName,
		saveState:     saveState,
		getState:      getState,
		currentState:  currentState,
	}

	for _, option := range options {
		option(stateMachine)
	}

	return stateMachine, nil
}

type ExecuterFunc[
STATE any,
OBJECT any,
STATE_NAME ~string,
OBJECT_KEY any,
] func(
	ctx context.Context,
	tx db.ITx,
	state STATE,
	object OBJECT,
	machine *StateMachine[STATE, OBJECT, STATE_NAME, OBJECT_KEY],
) error

func (r *StateMachine[
	STATE,
	OBJECT,
	STATE_NAME,
	OBJECT_KEY,
]) Execute(
	ctx context.Context,
	tx db.ITx,
	f ExecuterFunc[
	STATE,
	OBJECT,
	STATE_NAME,
	OBJECT_KEY,
],
) error {
	state, err := r.stateRegistry.Get(r.getStateName(r.object))
	if err != nil {

		return errors.Wrap(err, "stateRegistry.Get(initialStateName)")
	}
	r.currentState = state

	fn := func(ctx context.Context, tx db.ITx) error {
		err = f(ctx, tx, r.currentState, r.object, r)
		if err != nil {

			return errors.Wrap(err, "execute state")
		}

		err = r.saveState(ctx, r.object, tx)
		if err != nil {

			return errors.Wrap(err, "saveState")
		}

		return nil
	}

	return r.tx(ctx, tx, fn)
}

func (r *StateMachine[
	STATE,
	OBJECT,
	STATE_NAME,
	OBJECT_KEY,
]) Move(
	ctx context.Context,
	tx db.ITx,
	stateName STATE_NAME,
) error {
	if r.getStateName(r.object) == stateName {
		return nil
	}

	fn := func(ctx context.Context, tx db.ITx) error {
		state, err := r.stateRegistry.Get(stateName)
		if err != nil {

			return errors.Wrap(err, "get state")
		}
		r.currentState = state

		r.setStateName(r.object, stateName)

		err = r.saveState(ctx, r.object, tx)
		if err != nil {

			return errors.Wrap(err, "save state")
		}

		if r.afterReachStateFn != nil {
			err = r.afterReachStateFn(
				ctx,
				tx,
				r.currentState,
				r.object,
				r,
			)
			if err != nil {

				return errors.Wrap(err, "afterReachStateFn")
			}
		}

		return nil
	}

	return r.tx(ctx, tx, fn)
}

func (r *StateMachine[
	STATE,
	OBJECT,
	STATE_NAME,
	OBJECT_KEY,
]) Save(
	ctx context.Context,
	tx db.ITx,
) error {
	fn := func(ctx context.Context, tx db.ITx) error {
		err := r.saveState(ctx, r.object, tx)
		if err != nil {

			return errors.Wrap(err, "save state")
		}

		return nil
	}

	return r.tx(ctx, tx, fn)
}

func (r *StateMachine[
	STATE,
	OBJECT,
	STATE_NAME,
	OBJECT_KEY,
]) tx(ctx context.Context, tx db.ITx, fn func(ctx context.Context, tx db.ITx) error) error {
	return trans(ctx, tx, fn, r.db)
}

func (r *StateMachineFactory[
	STATE,
	OBJECT,
	STATE_NAME,
	OBJECT_KEY,
]) tx(ctx context.Context, tx db.ITx, fn func(ctx context.Context, tx db.ITx) error) error {
	return trans(ctx, tx, fn, r.db)
}

func trans(
	ctx context.Context,
	tx db.ITx,
	fn func(ctx context.Context, tx db.ITx) error,
	db db.IDatabase,
) error {
	if tx == nil {
		err := db.Transactional(ctx, fn)
		if err != nil {
			return errors.Wrap(err, "db.Transactional")
		}

		return nil
	}

	err := fn(ctx, tx)
	if err != nil {
		return errors.Wrap(err, "fn")
	}

	return nil
}
