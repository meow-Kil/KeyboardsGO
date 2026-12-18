package server

import (
	"net/http"

	"github.com/meow-Kil/KeyboardsGO/internal/adapters/web/server/dto"
	"github.com/meow-Kil/KeyboardsGO/internal/adapters/web/server/mapper"
)

func (s *Server) MuxKeyboard() {
	s.mux.HandleFunc("POST /register", s.handleRegister)
	s.mux.HandleFunc("POST /login", s.handleLogin)

	s.mux.HandleFunc("GET /keyboard", func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		s.writeJson(w, mapper.ToDtoList(s.keyboard.GetAll(ctx)))
	})

	s.mux.HandleFunc("GET /keyboard/{id}", func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		id := s.parseId(w, r)
		if id == 0 {
			return
		}
		keyboard := s.keyboard.Get(ctx, id)
		if keyboard == nil {
			s.fail(w, http.StatusNotFound, "Клавиатура не найдена")
			return
		}
		s.writeJson(w, mapper.ToDto(keyboard))
	})

	s.mux.HandleFunc("POST /keyboard", func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()

		if !s.isAdminAuthorized(r) {
			s.fail(w, http.StatusUnauthorized, "Требуется авторизация администратора")
			return
		}

		var keyboard dto.Keyboard
		if err := s.parseObject(w, r, &keyboard); err != nil {
			s.fail(w, http.StatusBadRequest, "Некорректные данные")
			return
		}

		newKeyboard := s.keyboard.New(ctx, *mapper.FromDto(&keyboard))
		s.writeJsonStatus(w, http.StatusCreated, dto.SuccessResponse[*dto.Keyboard]{
			Success: true,
			Message: "Клавиатура успешно добавлена",
			Data:    mapper.ToDto(newKeyboard),
		})
	})

	s.mux.HandleFunc("PUT /keyboard/{id}", func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()

		if !s.isAdminAuthorized(r) {
			s.fail(w, http.StatusUnauthorized, "Требуется авторизация администратора")
			return
		}

		id := s.parseId(w, r)
		if id == 0 {
			return
		}

		var keyboard dto.Keyboard
		if err := s.parseObject(w, r, &keyboard); err != nil {
			s.fail(w, http.StatusBadRequest, "Некорректные данные")
			return
		}

		updatedKeyboard := s.keyboard.Update(ctx, id, *mapper.FromDto(&keyboard))
		if updatedKeyboard == nil {
			s.fail(w, http.StatusNotFound, "Клавиатура не найдена")
			return
		}
		s.writeJson(w, dto.SuccessResponse[*dto.Keyboard]{
			Success: true,
			Message: "Клавиатура успешно обновлена",
			Data:    mapper.ToDto(updatedKeyboard),
		})
	})

	s.mux.HandleFunc("DELETE /keyboard/{id}", func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()

		if !s.isAdminAuthorized(r) {
			s.fail(w, http.StatusUnauthorized, "Требуется авторизация администратора")
			return
		}

		id := s.parseId(w, r)
		if id == 0 {
			return
		}

		if s.keyboard.Get(ctx, id) == nil {
			s.fail(w, http.StatusNotFound, "Клавиатура не найдена")
			return
		}

		s.keyboard.Delete(ctx, id)
		s.writeJson(w, dto.MessageResponse{
			Success: true,
			Message: "Клавиатура успешно удалена",
		})
	})
}

func (s *Server) MuxKeycapType() {

	s.mux.HandleFunc("GET /keycap_types", func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		if !s.isAuthorized(r) {
			s.fail(w, http.StatusUnauthorized, "Требуется авторизация")
			return
		}
		types := s.keycapType.GetAll(ctx)
		s.writeJson(w, mapper.ToKeycapTypeDtoList(types))
	})

	s.mux.HandleFunc("GET /keycap_types/{id}", func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		if !s.isAuthorized(r) {
			s.fail(w, http.StatusUnauthorized, "Требуется авторизация")
			return
		}
		id := s.parseId(w, r)
		if id == 0 {
			return
		}
		kt := s.keycapType.Get(ctx, id)
		if kt == nil {
			s.fail(w, http.StatusNotFound, "Тип не найден")
			return
		}
		s.writeJson(w, mapper.ToKeycapTypeDto(kt))
	})

	s.mux.HandleFunc("POST /keycap_types", func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		if !s.isAdminAuthorized(r) {
			s.fail(w, http.StatusUnauthorized, "Требуются права администратора")
			return
		}
		var req dto.KeycapType
		if err := s.parseObject(w, r, &req); err != nil {
			s.fail(w, http.StatusBadRequest, "Некорректные данные")
			return
		}
		created := s.keycapType.Create(ctx, *mapper.FromKeycapTypeDto(&req))
		s.writeJsonStatus(w, http.StatusCreated, dto.SuccessResponse[*dto.KeycapType]{
			Success: true,
			Message: "Тип кейкапа добавлен",
			Data:    mapper.ToKeycapTypeDto(created),
		})
	})

	s.mux.HandleFunc("PUT /keycap_types/{id}", func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		if !s.isAdminAuthorized(r) {
			s.fail(w, http.StatusUnauthorized, "Требуются права администратора")
			return
		}
		id := s.parseId(w, r)
		if id == 0 {
			return
		}
		var req dto.KeycapType
		if err := s.parseObject(w, r, &req); err != nil {
			s.fail(w, http.StatusBadRequest, "Некорректные данные")
			return
		}
		updated := s.keycapType.Update(ctx, id, *mapper.FromKeycapTypeDto(&req))
		if updated == nil {
			s.fail(w, http.StatusNotFound, "Тип не найден")
			return
		}
		s.writeJson(w, dto.SuccessResponse[*dto.KeycapType]{
			Success: true,
			Message: "Тип обновлён",
			Data:    mapper.ToKeycapTypeDto(updated),
		})
	})

	s.mux.HandleFunc("DELETE /keycap_types/{id}", func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		if !s.isAdminAuthorized(r) {
			s.fail(w, http.StatusUnauthorized, "Требуются права администратора")
			return
		}
		id := s.parseId(w, r)
		if id == 0 {
			return
		}
		if s.keycapType.Get(ctx, id) == nil {
			s.fail(w, http.StatusNotFound, "Тип не найден")
			return
		}
		s.keycapType.Delete(ctx, id)
		s.writeJson(w, dto.MessageResponse{
			Success: true,
			Message: "Тип удалён",
		})
	})
}