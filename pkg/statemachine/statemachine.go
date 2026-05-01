package statemachine

import (
	"context"

	"github.com/dzamyatin/state-machine/pkg/db"
	"github.com/go-faster/errors"
)

type StateMachineFactory[
	STATE any,
	OBJECT any,
	STATE_NAME ~string,
	OBJECT_KEY any,
	ROW db.IRow, ROWS db.IRows, RESULT db.Result, TX db.ITx[ROW, ROWS, RESULT],
] struct {
	db            db.IDatabase[ROW, ROWS, RESULT, TX]
	stateRegistry IStateRegistry[STATE_NAME, STATE]
	getStateName  func(OBJECT) STATE_NAME
	setStateName  func(OBJECT, STATE_NAME)
	saveState     func(context.Context, OBJECT, TX) error
	getState      func(context.Context, TX, OBJECT_KEY) (OBJECT, error)
	initState     func(context.Context, TX) (OBJECT, error)
	options       []Option[STATE, OBJECT, STATE_NAME, OBJECT_KEY, ROW, ROWS, RESULT, TX]
}

func NewStateMachineFactory[
	STATE any,
	OBJECT any,
	STATE_NAME ~string,
	OBJECT_KEY any,
	ROW db.IRow, ROWS db.IRows, RESULT db.Result, TX db.ITx[ROW, ROWS, RESULT],
](
	db db.IDatabase[ROW, ROWS, RESULT, TX],
	stateRegistry IStateRegistry[STATE_NAME, STATE],
	getStateName func(OBJECT) STATE_NAME,
	setStateName func(OBJECT, STATE_NAME),
	saveState func(context.Context, OBJECT, TX) error,
	getState func(context.Context, TX, OBJECT_KEY) (OBJECT, error),
	initState func(context.Context, TX) (OBJECT, error),
	options ...Option[STATE, OBJECT, STATE_NAME, OBJECT_KEY, ROW, ROWS, RESULT, TX],
) *StateMachineFactory[STATE, OBJECT, STATE_NAME, OBJECT_KEY, ROW, ROWS, RESULT, TX] {
	return &StateMachineFactory[STATE, OBJECT, STATE_NAME, OBJECT_KEY, ROW, ROWS, RESULT, TX]{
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

func (r *StateMachineFactory[STATE, OBJECT, STATE_NAME, OBJECT_KEY, ROW, ROWS, RESULT, TX]) Init(
	ctx context.Context,
	tx TX,
) (*StateMachine[STATE, OBJECT, STATE_NAME, OBJECT_KEY, ROW, ROWS, RESULT, TX], error) {
	var (
		err error
		obj OBJECT
	)

	err = r.tx(ctx, tx, func(ctx context.Context, tx TX) error {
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

func (r *StateMachineFactory[STATE, OBJECT, STATE_NAME, OBJECT_KEY, ROW, ROWS, RESULT, TX]) Get(
	ctx context.Context,
	object OBJECT,
) (*StateMachine[STATE, OBJECT, STATE_NAME, OBJECT_KEY, ROW, ROWS, RESULT, TX], error) {
	m, err := newStateMachine[STATE, OBJECT, STATE_NAME, OBJECT_KEY, ROW, ROWS, RESULT, TX](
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

func (r *StateMachineFactory[STATE, OBJECT, STATE_NAME, OBJECT_KEY, ROW, ROWS, RESULT, TX]) Load(
	ctx context.Context,
	id OBJECT_KEY,
	tx TX,
) (*StateMachine[STATE, OBJECT, STATE_NAME, OBJECT_KEY, ROW, ROWS, RESULT, TX], error) {
	var (
		object OBJECT
		err    error
	)
	fn := func(ctx context.Context, tx TX) error {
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
	STATE any, //interface
	OBJECT any, //main object
	STATE_NAME ~string,
	OBJECT_KEY any,
	ROW db.IRow, ROWS db.IRows, RESULT db.Result, TX db.ITx[ROW, ROWS, RESULT],
] struct {
	db            db.IDatabase[ROW, ROWS, RESULT, TX]
	object        OBJECT
	stateRegistry IStateRegistry[STATE_NAME, STATE]
	getStateName  func(OBJECT) STATE_NAME
	setStateName  func(OBJECT, STATE_NAME)
	saveState     func(context.Context, OBJECT, TX) error
	getState      func(context.Context, TX, OBJECT_KEY) (OBJECT, error)
	currentState  STATE

	afterReachStateFn ExecuterFunc[
		STATE,
		OBJECT,
		STATE_NAME,
		OBJECT_KEY,
		ROW, ROWS, RESULT, TX,
	]
}

func WithAfterReachStateFn[
	STATE any,
	OBJECT any,
	STATE_NAME ~string,
	OBJECT_KEY any,
	ROW db.IRow, ROWS db.IRows, RESULT db.Result, TX db.ITx[ROW, ROWS, RESULT],
](fn ExecuterFunc[
	STATE,
	OBJECT,
	STATE_NAME,
	OBJECT_KEY,
	ROW, ROWS, RESULT, TX,
]) Option[
	STATE,
	OBJECT,
	STATE_NAME,
	OBJECT_KEY,
	ROW, ROWS, RESULT, TX,
] {
	return func(machine *StateMachine[STATE, OBJECT, STATE_NAME, OBJECT_KEY, ROW, ROWS, RESULT, TX]) {
		machine.afterReachStateFn = fn
	}
}

type Option[
	STATE any,
	OBJECT any,
	STATE_NAME ~string,
	OBJECT_KEY any,
	ROW db.IRow, ROWS db.IRows, RESULT db.Result, TX db.ITx[ROW, ROWS, RESULT],
] func(machine *StateMachine[STATE, OBJECT, STATE_NAME, OBJECT_KEY, ROW, ROWS, RESULT, TX])

func newStateMachine[
	STATE any,
	OBJECT any,
	STATE_NAME ~string,
	OBJECT_KEY any,
	ROW db.IRow, ROWS db.IRows, RESULT db.Result, TX db.ITx[ROW, ROWS, RESULT],
](
	ctx context.Context,
	db db.IDatabase[ROW, ROWS, RESULT, TX],
	object OBJECT,
	stateRegistry IStateRegistry[STATE_NAME, STATE],
	getStateName func(OBJECT) STATE_NAME,
	setStateName func(OBJECT, STATE_NAME),
	saveState func(context.Context, OBJECT, TX) error,
	getState func(context.Context, TX, OBJECT_KEY) (OBJECT, error),
	options ...Option[
		STATE,
		OBJECT,
		STATE_NAME,
		OBJECT_KEY,
		ROW, ROWS, RESULT, TX,
	],
) (*StateMachine[STATE, OBJECT, STATE_NAME, OBJECT_KEY, ROW, ROWS, RESULT, TX], error) {
	currentStateName := getStateName(object)

	currentState, err := stateRegistry.Get(currentStateName)
	if err != nil {

		return nil, errors.Wrap(err, "getting current state")
	}

	stateMachine := &StateMachine[STATE, OBJECT, STATE_NAME, OBJECT_KEY, ROW, ROWS, RESULT, TX]{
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
	ROW db.IRow, ROWS db.IRows, RESULT db.Result, TX db.ITx[ROW, ROWS, RESULT],
] func(
	ctx context.Context,
	tx TX,
	state STATE,
	object OBJECT,
	machine *StateMachine[STATE, OBJECT, STATE_NAME, OBJECT_KEY, ROW, ROWS, RESULT, TX],
) error

func (r *StateMachine[
	STATE,
	OBJECT,
	STATE_NAME,
	OBJECT_KEY,
	ROW, ROWS, RESULT, TX,
]) Execute(
	ctx context.Context,
	tx TX,
	f ExecuterFunc[
		STATE,
		OBJECT,
		STATE_NAME,
		OBJECT_KEY,
		ROW, ROWS, RESULT, TX,
	],
) error {
	state, err := r.stateRegistry.Get(r.getStateName(r.object))
	if err != nil {

		return errors.Wrap(err, "stateRegistry.Get(initialStateName)")
	}
	r.currentState = state

	fn := func(ctx context.Context, tx TX) error {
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
	ROW, ROWS, RESULT, TX,
]) Move(
	ctx context.Context,
	tx TX,
	stateName STATE_NAME,
) error {
	if r.getStateName(r.object) == stateName {
		return nil
	}

	fn := func(ctx context.Context, tx TX) error {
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
	ROW, ROWS, RESULT, TX,
]) Save(
	ctx context.Context,
	tx TX,
) error {
	fn := func(ctx context.Context, tx TX) error {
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
	ROW, ROWS, RESULT, TX,
]) tx(ctx context.Context, tx TX, fn func(ctx context.Context, tx TX) error) error {
	return trans(ctx, tx, fn, r.db)
}

func (r *StateMachineFactory[
	STATE,
	OBJECT,
	STATE_NAME,
	OBJECT_KEY,
	ROW, ROWS, RESULT, TX,
]) tx(ctx context.Context, tx TX, fn func(ctx context.Context, tx TX) error) error {
	return trans(ctx, tx, fn, r.db)
}

func trans[ROW db.IRow, ROWS db.IRows, RESULT db.Result, TX db.ITx[ROW, ROWS, RESULT]](
	ctx context.Context,
	tx TX,
	fn func(ctx context.Context, tx TX) error,
	db db.IDatabase[ROW, ROWS, RESULT, TX],
) error {
	var chtx interface{} = tx

	if chtx == nil {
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
