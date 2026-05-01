```go

//State interface
type IState interface {
	GetStateName() entityshop.InvoiceStatus
	SetInvoiceItems(
		ctx context.Context,
		tx db.ITx,
		invoice *entityshop.Invoice,
		invoiceItems []entityshop.InvoiceItem,
	) error
}

//State registry
func NewStateRegistry(
	logger *zap.Logger,
	states ...IState,
) *StateRegistry {
	var stateMap = make(map[entityshop.InvoiceStatus]IState, len(states))
	for _, state := range states {
		stateMap[state.GetStateName()] = state
	}
	return &StateRegistry{
		logger: logger,
		state:  stateMap,
	}
}

//state factory
factory := statemachine.NewStateMachineFactory[
		IState, //state interface
		*entityshop.Invoice, //object contain state
		entityshop.InvoiceStatus, //type of state
		uuid.UUID, //state id
		   
		//database implementations
		db.IRow,
		db.IRows,
		db.Result,
		db.ITx,
	](
		dbs,
		stateRegistry,
		
		//extract state from object
		func(invoice *entityshop.Invoice) entityshop.InvoiceStatus {
			return invoice.Status
		},
		
		//set new state
		func(invoice *entityshop.Invoice, status entityshop.InvoiceStatus) {
			invoice.Status = status
		},
		
		//function to save object after state changes
		func(ctx context.Context, invoice *entityshop.Invoice, tx db.ITx) error {
			err := invoiceRepo.SaveInvoice(ctx, tx, *invoice)
			if err != nil {
				logger.Error("state save order", zap.Error(err))
				return errors.Wrap(err, "save order")
			}

			return nil
		},
		
		//get load state object function
		func(ctx context.Context, tx db.ITx, u uuid.UUID) (*entityshop.Invoice, error) {
			invoice, ok, err := invoiceRepo.GetInvoiceForUpdate(ctx, tx, u)
			if err != nil {
				logger.Error("state get invoice", zap.Error(err))
				return nil, errors.Wrap(err, "get invoice")
			}
			if !ok {
				logger.Error("state get invoice", zap.Error(errors.New("invoice not found")))
				return nil, errors.New("invoice not exists")
			}

			return &invoice, nil
		},
		
		//initial state object function
		func(ctx context.Context, tx db.ITx) (*entityshop.Invoice, error) {
			return &entityshop.Invoice{
				UUID: uuid.New(),
				Status:  entityshop.InvoiceStatusNew,
				Payment: "",
			}, nil
		},
	)

// example of usage
err = invoiceState.Execute(
		ctx,
		tx,
		func(
			ctx context.Context,
			tx db.ITx,
			state serviceinvoicestatemachine.IState,
			invoice *entityshop.Invoice,
			machine *serviceinvoicestatemachine.InvoiceStateMachine,
		) error {
			err = state.SetOrderUUID(invoice, order.Uuid)
			if err != nil {
				err = errors.Wrap(err, "set order uuid")
				return errors.Wrap(err, "set order uuid")
			}

			var invoiceItems []entityshop.InvoiceItem
			for _, item := range orderItems {
				invoiceItem := entityshop.InvoiceItem{
					UUID:          uuid.New(),
					InvoiceUUID:   invoice.UUID,
					OrderItemUUID: item.Uuid,
				}

				invoiceItem.Total = item.Total
				invoiceItems = append(invoiceItems, invoiceItem)
			}

			err = state.SetInvoiceItems(ctx, tx, invoice, invoiceItems)
			if err != nil {
				r.logger.Error("state.SetInvoiceItems", zap.Error(err))
				return errors.Wrap(err, "set invoice items")
			}

			return nil
		},
	)
	if err != nil {
		r.logger.Error("invoiceStateMachine.Execute", zap.Error(err))
		return errors.Wrap(err, "execute invoice state")
	}
```