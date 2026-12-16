package kafkaapi

import (
	"context"
	"fmt"
	"log"
	"strconv"
	"time"

	//"github.com/confluentinc/confluent-kafka-go/v2/kafka"

	"github.com/av-belyakov/placeholder_doc-basedb_bi.zone/constants"
	"github.com/av-belyakov/placeholder_doc-basedb_bi.zone/internal/supportingfunctions"
)

// topicsHandler обработчик топиков (подписок)
func (api *kafkaApiModule) topicsHandler(ctx context.Context) {
	defer api.wg.Done()

	for {
		select {
		case <-ctx.Done():
			log.Printf("%vthe kafka module, topics handler is stopped%v\n", constants.Ansi_Dark_Red, constants.Ansi_Reset)

			return

		default:
			start := time.Now()

			// ReadMessage(ctx) — «всё в одном»: читает сообщение и автоматически коммитит его offset после успешного возврата.
			// Это удобно для прототипов, но опасно в продакшене: если приложение упадёт сразу после возврата из ReadMessage,
			// но до реальной обработки, сообщение будет считаться «обработанным», хотя на деле потеряется.
			// FetchMessage(ctx) — только чтение. Offset не коммитится. Коммит нужно делать явно через
			// CommitMessages(ctx, msgs). Это даёт полный контроль и позволяет реализовать надёжную семантику
			// «at least once» (сообщение гарантированно обработается хотя бы раз).

			// таймаут для чтения, чтобы периодически проверять контекст
			readCtx, cancel := context.WithTimeout(ctx, 1*time.Second)
			msg, err := api.consumer.FetchMessage(readCtx)
			cancel()

			if err != nil {
				// ошибки чтения и обработки
				api.metrics.consumeErrors.Inc()

				if err == context.Canceled || err == context.DeadlineExceeded {
					// отмена контекста, проверяем основной контекст
					if ctx.Err() != nil {
						return
					}

					continue
				}

				api.logger.Send("error", fmt.Errorf("kafka reading message:%w", err).Error())

				continue
			}

			subjectType := "undefined_type"
			topicKey, ok := supportingfunctions.SearchValue(api.topics, msg.Topic)
			if ok {
				subjectType = topicKey
			}

			api.chFromModule <- SettingsChanOutput{
				SubjectType: subjectType,
				Data:        msg.Value,
			}

			// явное подтверждение получения сообщения (commit offset)
			if err := api.consumer.CommitMessages(ctx, msg); err != nil {
				api.logger.Send("error", fmt.Errorf("kafka commiting message:%w", err).Error())
			}

			// время обработки
			api.metrics.processingDuration.Observe(time.Since(start).Seconds())
			// количество байт с учетом их принадлежности к конкретному топику и значению
			api.metrics.consumedBytes.WithLabelValues(msg.Topic).Add(float64(len(msg.Value)))
			// количество полученных от брокера сообщений
			api.metrics.messagesConsumed.WithLabelValues(msg.Topic, strconv.Itoa(msg.Partition)).Inc()
		}
	}
}
