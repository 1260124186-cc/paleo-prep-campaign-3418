package notify

import "example.com/paleo-prep-campaign/internal/domain"

type Subscriber interface{ Handle(domain.Event) }

type FuncSubscriber func(domain.Event)

func (f FuncSubscriber) Handle(event domain.Event) { f(event) }
