package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/av-belyakov/placeholder_misp.bizone/constants"
	"github.com/av-belyakov/placeholder_misp.bizone/internal/decoderjsondocuments"
	"github.com/av-belyakov/placeholder_misp.bizone/internal/dicontainer"
	"github.com/av-belyakov/placeholder_misp.bizone/internal/documentgenerator"
	"github.com/av-belyakov/placeholder_misp.bizone/internal/handlers"
	"github.com/av-belyakov/placeholder_misp.bizone/internal/natsapi"
	"github.com/av-belyakov/placeholder_misp.bizone/internal/storageobjects"
	"github.com/av-belyakov/placeholder_misp.bizone/internal/supportingfunctions"
)

// NewRouter маршрутизатор сообщений внутри приложения
func NewRouter(dic *dicontainer.DiContainer) *ApplicationRouter {
	return &ApplicationRouter{
		diContainer: dic,
	}
}

func (r *ApplicationRouter) Start(ctx context.Context) error {
	logger := r.diContainer.Logger(ctx)

	chToNats := r.diContainer.NatsConnecter(ctx).GetChannelToModule()
	chFromNats := r.diContainer.NatsConnecter(ctx).GetChannelFromModule()
	chFromKafka := r.diContainer.KafkaConnecter(ctx).GetChannelFromModule()

	//очередь для хранения объектов с отложенной отправкой в канал
	storage, err := storageobjects.New(
		storageobjects.WithChannelSize[any](4),
		storageobjects.WithTimeTick[any](1),
		storageobjects.WithTimeToLive[any](r.diContainer.Configer().Get().TemporaryStorage.StorageObjectTTL),
	)
	if err != nil {
		return supportingfunctions.CustomError(err)
	}

	storage.Start(ctx)

	go func() {
		for {
			select {
			case <-ctx.Done():
				log.Printf("%vthe major router is stopped%v\n", constants.Ansi_Dark_Red, constants.Ansi_Reset)

				return

			case msg := <-chFromNats:
				switch msg.SubjectType {
				case "geoip information":
					// передача информации о географическом местоположении ip адресов
					//chToDB <- databasestorageapi.SettingsChanInput{
					//	Section: "information handling",
					//	Command: "add geoip information",
					//	Data:    msg.Data,
					//}

				case "sensor information":
					// местоположении и принадлежности сенсоров
					//chToDB <- databasestorageapi.SettingsChanInput{
					//	Section: "information handling",
					//	Command: "add sensor information",
					//	Data:    msg.Data,
					//}

				default:
					logger.Send("error", supportingfunctions.CustomError(errors.New("undefined subscription type")).Error())

				}

			case msg := <-chFromKafka:
				// сохранение информации по инцидентам во временом буфере
				// нужна небольшая задержка что бы объеденить несколько инцидентов с одним и темже id в один, а затем его обработать
				if msg.SubjectType == "incidents" {
					data, err := handlers.UnmarshalIncidentDocument(msg.Data)
					if err != nil {
						logger.Send("error", fmt.Sprintf("unpacking a json incident document - %s", err.Error()))

						return
					}

					// сохраняем объект для отложеного выполнения
					// ожидание истечения времени из параметра storageObject[n].timeSending
					storage.AddObject(
						r.diContainer.Configer().Get().TemporaryStorage.StorageDelayToSendObject,
						storageobjects.StorageObjectDataSettings[any]{
							Id:         data.Data.Id,
							ObjectType: data.Type,
							Data:       data,
						})
				}

			case data := <-storage.GetObjects():
				// обработка инцидента получаемого из кеша, если не использовать кеш и временную задержку
				// то придётся на каждое событие получаемое через Kafka дёргать IRP, события могут приходить
				// более чем 1 за сек., в том числе из=за буфера Kafka, будет большая нагрузка на IRP
				go func() {
					if ctx.Err() != nil {
						return
					}

					//
					// Внимание! Следует обратить внимание что при обработке инцидентов применять
					// нынешние правил из rules/mispmsgrule.yml без доработки, нельзя, так как
					// эти правила написаны для кейсов TheHive, инцидент IRP BI.ZONE имеет совсем
					// другую структуру
					// 

					startTime := time.Now()
					// делаем запроос к IRP что бы получить дополнительную информации по инциденту
					response, statusCode, err := r.diContainer.IrpConnecter().GetIncident(ctx, data.Id)
					if err != nil {
						logger.Send("error", fmt.Sprintf("incident request id '%s' from the IRP - %s", data.Id, err.Error()))

						return
					}

					logger.Send("info", fmt.Sprintf("the request to irp to receive the full incident '%s' was completed in %dms", data.Id, (time.Since(startTime)/time.Millisecond)))

					if statusCode != http.StatusOK {
						logger.Send("warning", fmt.Sprintf("requesting incident '%s' from the IRP returned the status code %d", data.Id, statusCode))

						return
					}

					chanDecoder, err := decoderjsondocuments.JsonDecoder(ctx, response)
					if err != nil {
						logger.Send("error", supportingfunctions.CustomError(fmt.Errorf("decoder a document type incident - %w", err)).Error())
					}

					/**
					
						тут надо сделать генерацию объектов MISP и передачу их модулю miasapi для дальнейшей обработки
					
					*/

					/*
					// генерируем проверенную структуру
					_, verifiedBiZoneIncident, listRawFields, err := documentgenerator.GeneratingVerifiedDocumentFromIncident(chanDecoder)
					if err != nil {
						logger.Send("error", supportingfunctions.CustomError(err).Error())
					}

					logger.Send("info", fmt.Sprintf("the incident '%s' document was successfully generated and transferred to the database", data.Id))

					if len(listRawFields) > 0 {
						logger.Send("incident_raw_fields", supportingfunctions.JoinRawFieldsToString(listRawFields, "incident key (id)", data.Id))
					}			

					// передача объекта в модуль взаимодействия с базой данных для дальнейшей загрузки данных в базу
					chToDB <- databasestorageapi.SettingsChanInput{
						Section: "handling irp incident",
						Command: "add incident",
						Data:    verifiedBiZoneIncident,
					}
					*/
				}()

			/**
			
				здесь нужен прием данных от модуля mispapi что бы дальше передать теги в IRP

			*/

			/*case msg := <-chFromDB:
				// пересылаются запросы на установку тега в TheHive, geoip информации
				// информации о место располажения и принадлежности сенсоров
				chToNats <- natsapi.SettingsChanInput{
					Command: msg.Command,
					RootId:  msg.Id,
					Data:    msg.Data,
				}
			}*/
		}
	}()

	return nil
}
